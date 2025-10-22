package websocket

import (
	"testing"
	"time"
)

func TestPriceDataStructure(t *testing.T) {
	priceData := PriceData{
		Symbol:    "BTCUSDT",
		Price:     "50000.00",
		Timestamp: 1234567890,
		Time:      time.Now(),
	}
	
	if priceData.Symbol != "BTCUSDT" {
		t.Errorf("Expected symbol 'BTCUSDT', got '%s'", priceData.Symbol)
	}
	
	if priceData.Price != "50000.00" {
		t.Errorf("Expected price '50000.00', got '%s'", priceData.Price)
	}
}

func TestTradeDataStructure(t *testing.T) {
	tradeData := TradeData{
		Symbol:       "BTCUSDT",
		Price:        "50000.00",
		Quantity:     "0.001",
		TradeTime:    1234567890,
		IsBuyerMaker: true,
		Time:         time.Now(),
	}
	
	if tradeData.Symbol != "BTCUSDT" {
		t.Errorf("Expected symbol 'BTCUSDT', got '%s'", tradeData.Symbol)
	}
	
	if tradeData.Price != "50000.00" {
		t.Errorf("Expected price '50000.00', got '%s'", tradeData.Price)
	}
	
	if tradeData.Quantity != "0.001" {
		t.Errorf("Expected quantity '0.001', got '%s'", tradeData.Quantity)
	}
	
	if !tradeData.IsBuyerMaker {
		t.Error("Expected IsBuyerMaker to be true")
	}
}

func TestNewBinanceWebSocket(t *testing.T) {
	tests := []struct {
		name        string
		testnet     bool
		expectedURL string
	}{
		{
			name:        "메인넷",
			testnet:     false,
			expectedURL: "wss://fstream.binance.com",
		},
		{
			name:        "테스트넷",
			testnet:     true,
			expectedURL: "wss://stream.binancefuture.com",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := NewBinanceWebSocket(tt.testnet)
			
			if ws.baseURL != tt.expectedURL {
				t.Errorf("Expected base URL '%s', got '%s'",
					tt.expectedURL, ws.baseURL)
			}
			
			if ws.reconnectDelay != 5*time.Second {
				t.Errorf("Expected reconnect delay 5s, got %v",
					ws.reconnectDelay)
			}
		})
	}
}

func TestWebSocketHandlerRegistration(t *testing.T) {
	ws := NewBinanceWebSocket(true)
	
	// 핸들러 등록 전
	if len(ws.priceHandlers) != 0 {
		t.Errorf("Expected 0 price handlers, got %d", len(ws.priceHandlers))
	}
	
	if len(ws.tradeHandlers) != 0 {
		t.Errorf("Expected 0 trade handlers, got %d", len(ws.tradeHandlers))
	}
	
	// 가격 핸들러 등록
	ws.OnPrice(func(data PriceData) {})
	
	if len(ws.priceHandlers) != 1 {
		t.Errorf("Expected 1 price handler, got %d", len(ws.priceHandlers))
	}
	
	// 체결 핸들러 등록
	ws.OnTrade(func(data TradeData) {})
	
	if len(ws.tradeHandlers) != 1 {
		t.Errorf("Expected 1 trade handler, got %d", len(ws.tradeHandlers))
	}
	
	// 다중 핸들러 등록
	ws.OnPrice(func(data PriceData) {})
	ws.OnTrade(func(data TradeData) {})
	
	if len(ws.priceHandlers) != 2 {
		t.Errorf("Expected 2 price handlers, got %d", len(ws.priceHandlers))
	}
	
	if len(ws.tradeHandlers) != 2 {
		t.Errorf("Expected 2 trade handlers, got %d", len(ws.tradeHandlers))
	}
}

func TestHandlePriceData(t *testing.T) {
	ws := NewBinanceWebSocket(true)
	
	receivedData := make(chan PriceData, 1)
	
	ws.OnPrice(func(data PriceData) {
		receivedData <- data
	})
	
	// 테스트 데이터
	testData := map[string]interface{}{
		"s": "BTCUSDT",
		"p": "50000.00",
		"E": float64(1234567890000),
	}
	
	ws.handlePriceData(testData)
	
	select {
	case data := <-receivedData:
		if data.Symbol != "BTCUSDT" {
			t.Errorf("Expected symbol 'BTCUSDT', got '%s'", data.Symbol)
		}
		if data.Price != "50000.00" {
			t.Errorf("Expected price '50000.00', got '%s'", data.Price)
		}
		if data.Timestamp != 1234567890000 {
			t.Errorf("Expected timestamp 1234567890000, got %d", data.Timestamp)
		}
	case <-time.After(1 * time.Second):
		t.Error("Timeout waiting for price data")
	}
}

func TestHandleTradeData(t *testing.T) {
	ws := NewBinanceWebSocket(true)
	
	receivedData := make(chan TradeData, 1)
	
	ws.OnTrade(func(data TradeData) {
		receivedData <- data
	})
	
	// 테스트 데이터
	testData := map[string]interface{}{
		"s": "BTCUSDT",
		"p": "50000.00",
		"q": "0.001",
		"T": float64(1234567890000),
		"m": true,
	}
	
	ws.handleTradeData(testData)
	
	select {
	case data := <-receivedData:
		if data.Symbol != "BTCUSDT" {
			t.Errorf("Expected symbol 'BTCUSDT', got '%s'", data.Symbol)
		}
		if data.Price != "50000.00" {
			t.Errorf("Expected price '50000.00', got '%s'", data.Price)
		}
		if data.Quantity != "0.001" {
			t.Errorf("Expected quantity '0.001', got '%s'", data.Quantity)
		}
		if !data.IsBuyerMaker {
			t.Error("Expected IsBuyerMaker to be true")
		}
	case <-time.After(1 * time.Second):
		t.Error("Timeout waiting for trade data")
	}
}

func TestIsConnected(t *testing.T) {
	ws := NewBinanceWebSocket(true)
	
	// 초기 상태는 연결되지 않음
	if ws.IsConnected() {
		t.Error("Expected not connected initially")
	}
	
	// 연결 상태 시뮬레이션
	ws.mu.Lock()
	ws.isConnected = true
	ws.mu.Unlock()
	
	if !ws.IsConnected() {
		t.Error("Expected connected after setting isConnected to true")
	}
	
	// 연결 해제
	ws.mu.Lock()
	ws.isConnected = false
	ws.mu.Unlock()
	
	if ws.IsConnected() {
		t.Error("Expected not connected after setting isConnected to false")
	}
}
