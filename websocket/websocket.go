package websocket

import (
	"encoding/json"
	"fmt"
	"log"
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

// BinanceWebSocket 바이낸스 웹소켓 클라이언트
type BinanceWebSocket struct {
	baseURL         string
	conn            *websocket.Conn
	mu              sync.RWMutex
	priceHandlers   []func(PriceData)
	tradeHandlers   []func(TradeData)
	reconnectDelay  time.Duration
	isConnected     bool
	stopChan        chan struct{}
	symbols         []string
	subscribePrice  bool
	subscribeTrade  bool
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

// Subscribe 심볼 구독 시작
func (ws *BinanceWebSocket) Subscribe(symbols []string, price, trade bool) error {
	ws.symbols = symbols
	ws.subscribePrice = price
	ws.subscribeTrade = trade

	return ws.connect()
}

// connect WebSocket 연결
func (ws *BinanceWebSocket) connect() error {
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

	log.Printf("Connecting to WebSocket: %s", url)

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return fmt.Errorf("websocket dial error: %w", err)
	}

	ws.mu.Lock()
	ws.conn = conn
	ws.isConnected = true
	ws.mu.Unlock()

	go ws.readMessages()
	go ws.keepAlive()

	log.Println("WebSocket connected successfully")
	return nil
}

// readMessages 메시지 읽기
func (ws *BinanceWebSocket) readMessages() {
	defer func() {
		ws.mu.Lock()
		ws.isConnected = false
		if ws.conn != nil {
			ws.conn.Close()
		}
		ws.mu.Unlock()

		// 재연결 시도
		select {
		case <-ws.stopChan:
			return
		default:
			log.Printf("Connection lost. Reconnecting in %v...", ws.reconnectDelay)
			time.Sleep(ws.reconnectDelay)
			if err := ws.connect(); err != nil {
				log.Printf("Reconnection failed: %v", err)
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
				log.Printf("Read error: %v", err)
				return
			}

			ws.handleMessage(message)
		}
	}
}

// handleMessage 메시지 처리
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
	handlers := ws.priceHandlers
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
	handlers := ws.tradeHandlers
	ws.mu.RUnlock()

	for _, handler := range handlers {
		go handler(tradeData)
	}
}

// keepAlive WebSocket 연결 유지
func (ws *BinanceWebSocket) keepAlive() {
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
					log.Printf("Ping error: %v", err)
				}
			}
			ws.mu.Unlock()
		}
	}
}

// Close WebSocket 연결 종료
func (ws *BinanceWebSocket) Close() {
	close(ws.stopChan)

	ws.mu.Lock()
	if ws.conn != nil {
		ws.conn.Close()
		ws.conn = nil
	}
	ws.isConnected = false
	ws.mu.Unlock()

	log.Println("WebSocket closed")
}

// IsConnected 연결 상태 확인
func (ws *BinanceWebSocket) IsConnected() bool {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.isConnected
}
