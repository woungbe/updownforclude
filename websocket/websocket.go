package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// PriceData 가격 데이터 구조체
type PriceData struct {
	Symbol    string    `json:"symbol"`
	Price     string    `json:"price"`
	Timestamp int64     `json:"timestamp"`
	Time      time.Time `json:"time"`
}

// TradeData 체결 데이터 구조체
type TradeData struct {
	Symbol       string    `json:"symbol"`
	Price        string    `json:"price"`
	Quantity     string    `json:"quantity"`
	TradeTime    int64     `json:"tradeTime"`
	IsBuyerMaker bool      `json:"isBuyerMaker"` // true면 매도, false면 매수
	Time         time.Time `json:"time"`
}

// ===== 추가: 주문 업데이트 이벤트(선물 ORDER_TRADE_UPDATE) =====
type WSOrderUpdate struct {
	Symbol        string  // 심볼
	OrderID       int64   // 주문 ID
	Side          string  // "BUY" | "SELL"
	PositionSide  string  // "LONG" | "SHORT"
	OrderType     string  // "MARKET" | "LIMIT" | "STOP_MARKET" | ...
	Status        string  // "NEW" | "FILLED" | "CANCELED" | ...
	ClosePosition bool    // 청산 주문 여부
	AvgPrice      float64 // 평균 체결가 (ap)
	ExecutedQty   float64 // 누적 체결수량 (z) 기준
	EventTime     int64
	Time          time.Time
}

// BinanceWebSocket 바이낸스 웹소켓 클라이언트
type BinanceWebSocket struct {
	baseURL        string

	// 퍼블릭 스트림 커넥션 (markPrice/aggTrade)
	conn           *websocket.Conn
	priceHandlers  []func(PriceData)
	tradeHandlers  []func(TradeData)

	// ===== 추가: 유저데이터 스트림 커넥션 (주문/체결 업데이트) =====
	userConn        *websocket.Conn
	orderHandlers   []func(WSOrderUpdate)

	mu             sync.RWMutex
	reconnectDelay time.Duration
	isConnected    bool
	stopChan       chan struct{}

	// 퍼블릭 스트림용 구독 상태
	symbols        []string
	subscribePrice bool
	subscribeTrade bool
}

// NewBinanceWebSocket 새로운 WebSocket 클라이언트 생성
func NewBinanceWebSocket(testnet bool) *BinanceWebSocket {
	baseURL := "wss://fstream.binance.com"
	if testnet {
		baseURL = "wss://stream.binancefuture.com"
	}

	return &BinanceWebSocket{
		baseURL:        baseURL,
		reconnectDelay: 5 * time.Second,
		stopChan:       make(chan struct{}),
		priceHandlers:  make([]func(PriceData), 0),
		tradeHandlers:  make([]func(TradeData), 0),
		orderHandlers:  make([]func(WSOrderUpdate), 0),
	}
}

// OnPrice 가격 업데이트 핸들러 등록
func (ws *BinanceWebSocket) OnPrice(handler func(PriceData)) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.priceHandlers = append(ws.priceHandlers, handler)
}

// OnTrade 체결 데이터 핸들러 등록
func (ws *BinanceWebSocket) OnTrade(handler func(TradeData)) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.tradeHandlers = append(ws.tradeHandlers, handler)
}

// ===== 추가: 주문 업데이트 핸들러 등록 =====
func (ws *BinanceWebSocket) OnOrderUpdate(handler func(WSOrderUpdate)) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.orderHandlers = append(ws.orderHandlers, handler)
}

// Subscribe 심볼 구독 시작 (퍼블릭 스트림)
func (ws *BinanceWebSocket) Subscribe(symbols []string, price, trade bool) error {
	ws.symbols = symbols
	ws.subscribePrice = price
	ws.subscribeTrade = trade

	return ws.connectPublic()
}

// ===== 추가: 유저데이터 스트림 구독 =====
// listenKey: REST로 발급받은 선물 User Data Stream listenKey
func (ws *BinanceWebSocket) SubscribeUserData(listenKey string) error {
	return ws.connectUserData(listenKey)
}

// connectPublic WebSocket 연결 (퍼블릭 스트림)
func (ws *BinanceWebSocket) connectPublic() error {
	streams := make([]string, 0)

	for _, symbol := range ws.symbols {
		symbolLower := strings.ToLower(symbol)
		if ws.subscribePrice {
			streams = append(streams, fmt.Sprintf("%s@markPrice@1s", symbolLower))
		}
		if ws.subscribeTrade {
			streams = append(streams, fmt.Sprintf("%s@aggTrade", symbolLower))
		}
	}

	if len(streams) == 0 {
		return fmt.Errorf("no streams to subscribe")
	}

	streamPath := "/stream?streams=" + strings.Join(streams, "/")
	url := ws.baseURL + streamPath

	log.Printf("Connecting to Public WebSocket: %s", url)

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return fmt.Errorf("websocket dial error: %w", err)
	}

	ws.mu.Lock()
	ws.conn = conn
	ws.isConnected = true
	ws.mu.Unlock()

	go ws.readMessages()
	go ws.keepAlivePublic()

	log.Println("Public WebSocket connected successfully")
	return nil
}

// ===== 추가: 유저데이터 스트림 연결 (/ws/<listenKey>) =====
func (ws *BinanceWebSocket) connectUserData(listenKey string) error {
	if strings.TrimSpace(listenKey) == "" {
		return fmt.Errorf("listenKey is empty")
	}

	// 유저데이터는 단일 스트림 경로 사용
	url := fmt.Sprintf("%s/ws/%s", ws.baseURL, listenKey)
	log.Printf("Connecting to UserData WebSocket: %s", url)

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return fmt.Errorf("user data websocket dial error: %w", err)
	}

	ws.mu.Lock()
	// 기존 userConn 이 있다면 교체
	if ws.userConn != nil {
		_ = ws.userConn.Close()
	}
	ws.userConn = conn
	ws.mu.Unlock()

	go ws.readUserMessages()

	log.Println("UserData WebSocket connected successfully")
	return nil
}

// readMessages 메시지 읽기 (퍼블릭 스트림)
func (ws *BinanceWebSocket) readMessages() {
	defer func() {
		ws.mu.Lock()
		ws.isConnected = false
		if ws.conn != nil {
			ws.conn.Close()
		}
		ws.mu.Unlock()

		// 재연결 시도 (퍼블릭 스트림)
		select {
		case <-ws.stopChan:
			return
		default:
			log.Printf("Public connection lost. Reconnecting in %v...", ws.reconnectDelay)
			time.Sleep(ws.reconnectDelay)
			if err := ws.connectPublic(); err != nil {
				log.Printf("Public reconnection failed: %v", err)
			}
		}
	}()

	for {
		select {
		case <-ws.stopChan:
			return
		default:
			_, message, err := ws.conn.ReadMessage()
			if err != nil {
				log.Printf("Public read error: %v", err)
				return
			}
			ws.handleMessage(message)
		}
	}
}

// ===== 추가: readUserMessages (유저데이터) =====
func (ws *BinanceWebSocket) readUserMessages() {
	defer func() {
		ws.mu.Lock()
		if ws.userConn != nil {
			ws.userConn.Close()
			ws.userConn = nil
		}
		ws.mu.Unlock()
	}()

	for {
		select {
		case <-ws.stopChan:
			return
		default:
			ws.mu.RLock()
			c := ws.userConn
			ws.mu.RUnlock()
			if c == nil {
				return
			}
			_, message, err := c.ReadMessage()
			if err != nil {
				log.Printf("UserData read error: %v", err)
				return
			}
			ws.handleUserMessage(message)
		}
	}
}

// handleMessage 메시지 처리 (퍼블릭 스트림)
func (ws *BinanceWebSocket) handleMessage(message []byte) {
	var rawMsg map[string]interface{}
	if err := json.Unmarshal(message, &rawMsg); err != nil {
		log.Printf("JSON unmarshal error: %v", err)
		return
	}

	stream, ok := rawMsg["stream"].(string)
	if !ok {
		return
	}

	data, ok := rawMsg["data"].(map[string]interface{})
	if !ok {
		return
	}

	// 가격 데이터 처리
	if strings.Contains(stream, "@markPrice") {
		ws.handlePriceData(data)
	}

	// 체결 데이터 처리
	if strings.Contains(stream, "@aggTrade") {
		ws.handleTradeData(data)
	}
}

// ===== 추가: handleUserMessage (유저데이터) =====
func (ws *BinanceWebSocket) handleUserMessage(message []byte) {
	// 선물 User Data Stream 예: { "e":"ORDER_TRADE_UPDATE", "E":..., "o":{ ... } }
	var raw map[string]interface{}
	if err := json.Unmarshal(message, &raw); err != nil {
		log.Printf("UserData JSON error: %v", err)
		return
	}

	evt, _ := raw["e"].(string)
	if evt != "ORDER_TRADE_UPDATE" {
		return
	}

	eventTimeF, _ := raw["E"].(float64)
	eventTime := int64(eventTimeF)

	o, ok := raw["o"].(map[string]interface{})
	if !ok {
		return
	}

	// 필요한 필드 파싱
	symbol, _ := o["s"].(string)           // 심볼
	orderIDF, _ := o["i"].(float64)        // 주문 ID (JSON은 모두 float64로 온다)
	side, _ := o["S"].(string)             // "BUY" | "SELL"
	positionSide, _ := o["ps"].(string)    // "LONG" | "SHORT"
	orderType, _ := o["o"].(string)        // "STOP_MARKET" 등
	orderTypes, _ := o["ot"].(string)      // "STOP_MARKET" 등
	status, _ := o["X"].(string)           // "NEW" | "FILLED" ...
	closePos, _ := o["cp"].(bool)          // ClosePosition
	apStr, _ := o["ap"].(string)           // 평균 체결가
	zStr, _ := o["z"].(string)             // 누적 체결 수량

	ap, _ := strconv.ParseFloat(apStr, 64)
	z, _ := strconv.ParseFloat(zStr, 64)

	if orderType == "MARKET" && orderTypes == "STOP_MARKET" || orderTypes == "TAKE_PROFIT_MARKET" {
		orderType = orderTypes
	}


	update := WSOrderUpdate{
		Symbol:        symbol,
		OrderID:       int64(orderIDF),
		Side:          side,
		PositionSide:  positionSide,
		OrderType:     orderType,
		Status:        status,
		ClosePosition: closePos,
		AvgPrice:      ap,
		ExecutedQty:   z,
		EventTime:     eventTime,
		Time:          time.UnixMilli(eventTime),
	}

	ws.mu.RLock()
	handlers := make([]func(WSOrderUpdate), len(ws.orderHandlers))
	copy(handlers, ws.orderHandlers)
	ws.mu.RUnlock()

	for _, h := range handlers {
		go h(update)
	}
}

// handlePriceData 가격 데이터 처리
func (ws *BinanceWebSocket) handlePriceData(data map[string]interface{}) {
	symbol, _ := data["s"].(string)
	price, _ := data["p"].(string)
	timestamp, _ := data["E"].(float64)

	priceData := PriceData{
		Symbol:    symbol,
		Price:     price,
		Timestamp: int64(timestamp),
		Time:      time.UnixMilli(int64(timestamp)),
	}

	ws.mu.RLock()
	handlers := make([]func(PriceData), len(ws.priceHandlers))
	copy(handlers, ws.priceHandlers)
	ws.mu.RUnlock()

	for _, handler := range handlers {
		go handler(priceData)
	}
}

// handleTradeData 체결 데이터 처리
func (ws *BinanceWebSocket) handleTradeData(data map[string]interface{}) {
	symbol, _ := data["s"].(string)
	price, _ := data["p"].(string)
	quantity, _ := data["q"].(string)
	tradeTime, _ := data["T"].(float64)
	isBuyerMaker, _ := data["m"].(bool)

	tradeData := TradeData{
		Symbol:       symbol,
		Price:        price,
		Quantity:     quantity,
		TradeTime:    int64(tradeTime),
		IsBuyerMaker: isBuyerMaker,
		Time:         time.UnixMilli(int64(tradeTime)),
	}

	ws.mu.RLock()
	handlers := make([]func(TradeData), len(ws.tradeHandlers))
	copy(handlers, ws.tradeHandlers)
	ws.mu.RUnlock()

	for _, handler := range handlers {
		go handler(tradeData)
	}
}

// keepAlivePublic WebSocket 연결 유지 (퍼블릭)
func (ws *BinanceWebSocket) keepAlivePublic() {
	ticker := time.NewTicker(3 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ws.stopChan:
			return
		case <-ticker.C:
			ws.mu.Lock()
			if ws.conn != nil && ws.isConnected {
				if err := ws.conn.WriteMessage(websocket.PongMessage, nil); err != nil {
					log.Printf("Public ping error: %v", err)
				}
			}
			ws.mu.Unlock()
		}
	}
}

// Close WebSocket 연결 종료 (퍼블릭 + 유저데이터)
func (ws *BinanceWebSocket) Close() {
	close(ws.stopChan)

	ws.mu.Lock()
	if ws.conn != nil {
		_ = ws.conn.Close()
		ws.conn = nil
	}
	if ws.userConn != nil {
		_ = ws.userConn.Close()
		ws.userConn = nil
	}
	ws.isConnected = false
	ws.mu.Unlock()

	log.Println("WebSocket closed")
}

// IsConnected 연결 상태 확인 (퍼블릭)
func (ws *BinanceWebSocket) IsConnected() bool {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.isConnected
}
