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

// AccountUpdate 계정 업데이트 이벤트
type AccountUpdate struct {
	EventType string `json:"e"`
	EventTime int64  `json:"E"`
	Balances  []struct {
		Asset              string `json:"a"`
		WalletBalance      string `json:"wb"`
		CrossWalletBalance string `json:"cw"`
		BalanceChange      string `json:"bc"`
	} `json:"B"`
	Positions []struct {
		Symbol        string `json:"s"`
		PositionAmt   string `json:"pa"`
		EntryPrice    string `json:"ep"`
		UnrealizedPnL string `json:"up"`
		MarginType    string `json:"mt"`
		IsolatedWallet string `json:"iw"`
		PositionSide  string `json:"ps"`
	} `json:"P"`
}

// OrderUpdate 주문 업데이트 이벤트
type OrderUpdate struct {
	EventType       string `json:"e"`
	EventTime       int64  `json:"E"`
	Symbol          string `json:"s"`
	ClientOrderId   string `json:"c"`
	Side            string `json:"S"`
	OrderType       string `json:"o"`
	TimeInForce     string `json:"f"`
	OrigQty         string `json:"q"`
	Price           string `json:"p"`
	AvgPrice        string `json:"ap"`
	StopPrice       string `json:"sp"`
	ExecutionType   string `json:"x"`
	OrderStatus     string `json:"X"`
	OrderId         int64  `json:"i"`
	LastFilledQty   string `json:"l"`
	AccumulatedQty  string `json:"z"`
	LastFilledPrice string `json:"L"`
	CommissionAsset string `json:"N"`
	Commission      string `json:"n"`
	TradeTime       int64  `json:"T"`
	TradeId         int64  `json:"t"`
	RealizedProfit  string `json:"rp"`
	PositionSide    string `json:"ps"`
	WorkingType     string `json:"wt"`
	OrigType        string `json:"ot"`
}

// UserDataWebSocket 유저 데이터 웹소켓 클라이언트
type UserDataWebSocket struct {
	baseURL              string
	listenKey            string
	conn                 *websocket.Conn
	mu                   sync.RWMutex
	accountUpdateHandlers []func(AccountUpdate)
	orderUpdateHandlers   []func(OrderUpdate)
	reconnectDelay       time.Duration
	isConnected          bool
	stopChan             chan struct{}
	keepAliveTicker      *time.Ticker
}

// NewUserDataWebSocket 새로운 유저 데이터 웹소켓 클라이언트 생성
func NewUserDataWebSocket(testnet bool, listenKey string) *UserDataWebSocket {
	baseURL := "wss://fstream.binance.com"
	if testnet {
		baseURL = "wss://stream.binancefuture.com"
	}

	return &UserDataWebSocket{
		baseURL:               baseURL,
		listenKey:             listenKey,
		reconnectDelay:        5 * time.Second,
		stopChan:              make(chan struct{}),
		accountUpdateHandlers: make([]func(AccountUpdate), 0),
		orderUpdateHandlers:   make([]func(OrderUpdate), 0),
	}
}

// OnAccountUpdate 계정 업데이트 핸들러 등록
func (ws *UserDataWebSocket) OnAccountUpdate(handler func(AccountUpdate)) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.accountUpdateHandlers = append(ws.accountUpdateHandlers, handler)
}

// OnOrderUpdate 주문 업데이트 핸들러 등록
func (ws *UserDataWebSocket) OnOrderUpdate(handler func(OrderUpdate)) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.orderUpdateHandlers = append(ws.orderUpdateHandlers, handler)
}

// Connect 웹소켓 연결
func (ws *UserDataWebSocket) Connect() error {
	url := fmt.Sprintf("%s/ws/%s", ws.baseURL, ws.listenKey)
	
	log.Printf("Connecting to User Data Stream: %s", url)
	
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return fmt.Errorf("websocket dial error: %w", err)
	}
	
	ws.mu.Lock()
	ws.conn = conn
	ws.isConnected = true
	ws.mu.Unlock()
	
	go ws.readMessages()
	
	log.Println("User Data WebSocket connected successfully")
	return nil
}

// readMessages 메시지 읽기
func (ws *UserDataWebSocket) readMessages() {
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
			log.Printf("User Data Stream connection lost. Reconnecting in %v...", ws.reconnectDelay)
			time.Sleep(ws.reconnectDelay)
			if err := ws.Connect(); err != nil {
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
func (ws *UserDataWebSocket) handleMessage(message []byte) {
	var rawMsg map[string]interface{}
	if err := json.Unmarshal(message, &rawMsg); err != nil {
		log.Printf("JSON unmarshal error: %v", err)
		return
	}
	
	eventType, ok := rawMsg["e"].(string)
	if !ok {
		return
	}
	
	switch strings.ToUpper(eventType) {
	case "ACCOUNT_UPDATE":
		ws.handleAccountUpdate(message)
	case "ORDER_TRADE_UPDATE":
		ws.handleOrderUpdate(message)
	}
}

// handleAccountUpdate 계정 업데이트 처리
func (ws *UserDataWebSocket) handleAccountUpdate(message []byte) {
	var update AccountUpdate
	if err := json.Unmarshal(message, &update); err != nil {
		log.Printf("Account update unmarshal error: %v", err)
		return
	}
	
	ws.mu.RLock()
	handlers := ws.accountUpdateHandlers
	ws.mu.RUnlock()
	
	for _, handler := range handlers {
		go handler(update)
	}
}

// handleOrderUpdate 주문 업데이트 처리
func (ws *UserDataWebSocket) handleOrderUpdate(message []byte) {
	var update OrderUpdate
	if err := json.Unmarshal(message, &update); err != nil {
		log.Printf("Order update unmarshal error: %v", err)
		return
	}
	
	ws.mu.RLock()
	handlers := ws.orderUpdateHandlers
	ws.mu.RUnlock()
	
	for _, handler := range handlers {
		go handler(update)
	}
}

// Close 웹소켓 연결 종료
func (ws *UserDataWebSocket) Close() {
	close(ws.stopChan)
	
	ws.mu.Lock()
	if ws.conn != nil {
		ws.conn.Close()
		ws.conn = nil
	}
	ws.isConnected = false
	ws.mu.Unlock()
	
	log.Println("User Data WebSocket closed")
}

// IsConnected 연결 상태 확인
func (ws *UserDataWebSocket) IsConnected() bool {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.isConnected
}

// SetListenKey 리슨 키 업데이트
func (ws *UserDataWebSocket) SetListenKey(listenKey string) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.listenKey = listenKey
}
