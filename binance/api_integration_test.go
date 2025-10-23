package binance

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// Mock HTTP 서버를 사용한 통합 테스트

func TestGetMarketInfo(t *testing.T) {
	// Mock 서버 생성
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 요청 검증
		if r.URL.Path != "/fapi/v1/exchangeInfo" {
			t.Errorf("Expected path /fapi/v1/exchangeInfo, got %s", r.URL.Path)
		}
		
		symbol := r.URL.Query().Get("symbol")
		if symbol != "XRPUSDT" {
			t.Errorf("Expected symbol XRPUSDT, got %s", symbol)
		}
		
		// Mock 응답
		response := map[string]interface{}{
			"symbols": []map[string]interface{}{
				{
					"symbol":            "XRPUSDT",
					"pricePrecision":    2,
					"quantityPrecision": 3,
					"filters": []map[string]interface{}{
						{
							"filterType": "LOT_SIZE",
							"minQty":     "0.001",
							"maxQty":     "1000.0",
							"stepSize":   "0.001",
						},
						{
							"filterType": "MIN_NOTIONAL",
							"notional":   "5.0",
						},
						{
							"filterType": "PRICE_FILTER",
							"tickSize":   "0.01",
						},
					},
				},
			},
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()
	
	// API 클라이언트 생성 (Mock 서버 URL 사용)
	api := NewBinanceFuturesAPI("test_key", "test_secret", false)
	api.baseURL = server.URL
	
	// 테스트 실행
	info, err := api.GetMarketInfo("XRPUSDT")
	if err != nil {
		t.Fatalf("GetMarketInfo failed: %v", err)
	}
	
	// 검증
	if info.Symbol != "XRPUSDT" {
		t.Errorf("Expected symbol XRPUSDT, got %s", info.Symbol)
	}
	
	if info.MinQty != 0.001 {
		t.Errorf("Expected minQty 0.001, got %.8f", info.MinQty)
	}
	
	if info.MaxQty != 1000.0 {
		t.Errorf("Expected maxQty 1000.0, got %.2f", info.MaxQty)
	}
	
	if info.StepSize != 0.001 {
		t.Errorf("Expected stepSize 0.001, got %.8f", info.StepSize)
	}
	
	if info.MinNotional != 5.0 {
		t.Errorf("Expected minNotional 5.0, got %.2f", info.MinNotional)
	}
	
	if info.TickSize != 0.01 {
		t.Errorf("Expected tickSize 0.01, got %.8f", info.TickSize)
	}
	
	if info.PricePrecision != 2 {
		t.Errorf("Expected pricePrecision 2, got %d", info.PricePrecision)
	}
	
	if info.QuantityPrecision != 3 {
		t.Errorf("Expected quantityPrecision 3, got %d", info.QuantityPrecision)
	}
}

func TestGetMarketInfoNotFound(t *testing.T) {
	// Mock 서버 - 심볼이 존재하지 않는 경우
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"symbols": []map[string]interface{}{},
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()
	
	api := NewBinanceFuturesAPI("test_key", "test_secret", false)
	api.baseURL = server.URL
	
	_, err := api.GetMarketInfo("INVALID")
	if err == nil {
		t.Error("Expected error for invalid symbol, got nil")
	}
	
	if err.Error() != "symbol not found: INVALID" {
		t.Errorf("Expected 'symbol not found' error, got: %v", err)
	}
}

func TestSetLeverage(t *testing.T) {
	// Mock 서버
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 요청 검증
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}
		
		if r.URL.Path != "/fapi/v1/leverage" {
			t.Errorf("Expected path /fapi/v1/leverage, got %s", r.URL.Path)
		}
		
		// API 키 헤더 확인
		apiKey := r.Header.Get("X-MBX-APIKEY")
		if apiKey != "test_key" {
			t.Errorf("Expected API key 'test_key', got '%s'", apiKey)
		}
		
		// Query 파라미터 파싱
		r.ParseForm()
		symbol := r.Form.Get("symbol")
		leverage := r.Form.Get("leverage")
		timestamp := r.Form.Get("timestamp")
		signature := r.Form.Get("signature")
		
		if symbol != "XRPUSDT" {
			t.Errorf("Expected symbol XRPUSDT, got %s", symbol)
		}
		
		if leverage != "20" {
			t.Errorf("Expected leverage 20, got %s", leverage)
		}
		
		if timestamp == "" {
			t.Error("Expected timestamp to be present")
		}
		
		if signature == "" {
			t.Error("Expected signature to be present")
		}
		
		// Mock 응답
		response := map[string]interface{}{
			"leverage": 20,
			"symbol":   "XRPUSDT",
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()
	
	api := NewBinanceFuturesAPI("test_key", "test_secret", false)
	api.baseURL = server.URL
	
	err := api.SetLeverage("XRPUSDT", 20)
	if err != nil {
		t.Fatalf("SetLeverage failed: %v", err)
	}
}

func TestMarketOrder(t *testing.T) {
	tests := []struct {
		name       string
		params     OrderParams
		wantSymbol string
		wantSide   string
		wantType   string
	}{
		{
			name: "시장가 매수 주문",
			params: OrderParams{
				Symbol:       "XRPUSDT",
				PositionSide: "LONG",
				Side:         "BUY",
				Quantity:     0.001,
			},
			wantSymbol: "XRPUSDT",
			wantSide:   "BUY",
			wantType:   "MARKET",
		},
		{
			name: "시장가 매도 주문 (SHORT)",
			params: OrderParams{
				Symbol:       "ETHUSDT",
				PositionSide: "SHORT",
				Side:         "SELL",
				Quantity:     0.01,
			},
			wantSymbol: "ETHUSDT",
			wantSide:   "SELL",
			wantType:   "MARKET",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock 서버
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// 요청 검증
				if r.Method != "POST" {
					t.Errorf("Expected POST method, got %s", r.Method)
				}
				
				if r.URL.Path != "/fapi/v1/order" {
					t.Errorf("Expected path /fapi/v1/order, got %s", r.URL.Path)
				}
				
				// Body 파싱
				r.ParseForm()
				symbol := r.Form.Get("symbol")
				side := r.Form.Get("side")
				orderType := r.Form.Get("type")
				quantity := r.Form.Get("quantity")
				
				if symbol != tt.wantSymbol {
					t.Errorf("Expected symbol %s, got %s", tt.wantSymbol, symbol)
				}
				
				if side != tt.wantSide {
					t.Errorf("Expected side %s, got %s", tt.wantSide, side)
				}
				
				if orderType != tt.wantType {
					t.Errorf("Expected type %s, got %s", tt.wantType, orderType)
				}
				
				if quantity == "" {
					t.Error("Expected quantity to be present")
				}
				
				positionSide := r.Form.Get("positionSide")
				if positionSide == "" {
					t.Error("Expected positionSide to be present")
				}
				
				// Mock 응답
				response := map[string]interface{}{
					"orderId":       12345678,
					"symbol":        symbol,
					"side":          side,
					"type":          orderType,
					"status":        "FILLED",
					"origQty":       quantity,
					"executedQty":   quantity,
					"avgPrice":      "50000.00",
				}
				
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()
			
			api := NewBinanceFuturesAPI("test_key", "test_secret", false)
			api.baseURL = server.URL
			
			result, err := api.MarketOrder(tt.params)
			if err != nil {
				t.Fatalf("MarketOrder failed: %v", err)
			}
			
			// 응답 검증
			if result["symbol"] != tt.wantSymbol {
				t.Errorf("Expected symbol %s in response, got %v", tt.wantSymbol, result["symbol"])
			}
			
			if result["side"] != tt.wantSide {
				t.Errorf("Expected side %s in response, got %v", tt.wantSide, result["side"])
			}
			
			if result["type"] != tt.wantType {
				t.Errorf("Expected type %s in response, got %v", tt.wantType, result["type"])
			}
			
			if result["status"] != "FILLED" {
				t.Errorf("Expected status FILLED, got %v", result["status"])
			}
		})
	}
}

func TestStopMarketOrder(t *testing.T) {
	tests := []struct {
		name          string
		params        OrderParams
		wantSymbol    string
		wantSide      string
		wantType      string
		wantStopPrice string
	}{
		{
			name: "스탑 마켓 매도 주문",
			params: OrderParams{
				Symbol:        "XRPUSDT",
				PositionSide:  "LONG",
				Side:          "SELL",
				Type:          "STOP_MARKET",
				Quantity:      0.001,
				StopPrice:     48000.0,
				ClosePosition: true,
				WorkingType:   "MARK_PRICE",
			},
			wantSymbol:    "XRPUSDT",
			wantSide:      "SELL",
			wantType:      "STOP_MARKET",
			wantStopPrice: "48000",
		},
		{
			name: "스탑 마켓 매수 주문",
			params: OrderParams{
				Symbol:        "ETHUSDT",
				PositionSide:  "SHORT",
				Side:          "BUY",
				Type:          "STOP_MARKET",
				Quantity:      0.01,
				StopPrice:     3200.0,
				ClosePosition: true,
				WorkingType:   "MARK_PRICE",
			},
			wantSymbol:    "ETHUSDT",
			wantSide:      "BUY",
			wantType:      "STOP_MARKET",
			wantStopPrice: "3200",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock 서버
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// 요청 검증
				r.ParseForm()
				symbol := r.Form.Get("symbol")
				side := r.Form.Get("side")
				orderType := r.Form.Get("type")
				stopPrice := r.Form.Get("stopPrice")
				quantity := r.Form.Get("quantity")
				
				if symbol != tt.wantSymbol {
					t.Errorf("Expected symbol %s, got %s", tt.wantSymbol, symbol)
				}
				
				if side != tt.wantSide {
					t.Errorf("Expected side %s, got %s", tt.wantSide, side)
				}
				
				if orderType != tt.wantType {
					t.Errorf("Expected type %s, got %s", tt.wantType, orderType)
				}
				
				if stopPrice != tt.wantStopPrice {
					t.Errorf("Expected stopPrice %s, got %s", tt.wantStopPrice, stopPrice)
				}
				
				if quantity == "" {
					t.Error("Expected quantity to be present")
				}
				
				positionSide := r.Form.Get("positionSide")
				if positionSide == "" {
					t.Error("Expected positionSide to be present")
				}
				
				// Mock 응답
				response := map[string]interface{}{
					"orderId":   12345678,
					"symbol":    symbol,
					"side":      side,
					"type":      orderType,
					"status":    "NEW",
					"stopPrice": stopPrice,
					"origQty":   quantity,
				}
				
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()
			
			api := NewBinanceFuturesAPI("test_key", "test_secret", false)
			api.baseURL = server.URL
			
			result, err := api.StopMarketOrder(tt.params)
			if err != nil {
				t.Fatalf("StopMarketOrder failed: %v", err)
			}
			
			// 응답 검증
			if result["symbol"] != tt.wantSymbol {
				t.Errorf("Expected symbol %s in response, got %v", tt.wantSymbol, result["symbol"])
			}
			
			if result["type"] != tt.wantType {
				t.Errorf("Expected type %s in response, got %v", tt.wantType, result["type"])
			}
			
			if result["status"] != "NEW" {
				t.Errorf("Expected status NEW, got %v", result["status"])
			}
		})
	}
}

func TestSetTPSL(t *testing.T) {
	tests := []struct {
		name          string
		params        TPSLParams
		wantSymbol    string
		wantSide      string
		wantType      string
		wantStopPrice string
		wantPrice     string
	}{
		{
			name: "TP 마켓 주문 (LONG 포지션)",
			params: TPSLParams{
				Symbol:        "XRPUSDT",
				PositionSide:  "LONG",
				Side:          "SELL",
				Type:          "TAKE_PROFIT_MARKET",
				StopPrice:     51000.0,
				ClosePosition: true,
				WorkingType:   "MARK_PRICE",
			},
			wantSymbol:    "XRPUSDT",
			wantSide:      "SELL",
			wantType:      "TAKE_PROFIT_MARKET",
			wantStopPrice: "51000",
			wantPrice:     "",
		},
		{
			name: "TP 마켓 주문 (SHORT 포지션)",
			params: TPSLParams{
				Symbol:        "ETHUSDT",
				PositionSide:  "SHORT",
				Side:          "BUY",
				Type:          "TAKE_PROFIT_MARKET",
				StopPrice:     2900.0,
				ClosePosition: true,
				WorkingType:   "MARK_PRICE",
			},
			wantSymbol:    "ETHUSDT",
			wantSide:      "BUY",
			wantType:      "TAKE_PROFIT_MARKET",
			wantStopPrice: "2900",
			wantPrice:     "",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock 서버
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// 요청 검증
				r.ParseForm()
				symbol := r.Form.Get("symbol")
				side := r.Form.Get("side")
				orderType := r.Form.Get("type")
				stopPrice := r.Form.Get("stopPrice")
				price := r.Form.Get("price")
				
				if symbol != tt.wantSymbol {
					t.Errorf("Expected symbol %s, got %s", tt.wantSymbol, symbol)
				}
				
				if side != tt.wantSide {
					t.Errorf("Expected side %s, got %s", tt.wantSide, side)
				}
				
				if orderType != tt.wantType {
					t.Errorf("Expected type %s, got %s", tt.wantType, orderType)
				}
				
				if stopPrice != tt.wantStopPrice {
					t.Errorf("Expected stopPrice %s, got %s", tt.wantStopPrice, stopPrice)
				}
				
				if tt.wantPrice != "" && price != tt.wantPrice {
					t.Errorf("Expected price %s, got %s", tt.wantPrice, price)
				}
				
				positionSide := r.Form.Get("positionSide")
				if positionSide == "" {
					t.Error("Expected positionSide to be present")
				}
				
				closePosition := r.Form.Get("closePosition")
				if closePosition != "true" {
					t.Error("Expected closePosition to be true")
				}
				
				// Mock 응답
				response := map[string]interface{}{
					"orderId":   12345678,
					"symbol":    symbol,
					"side":      side,
					"type":      orderType,
					"status":    "NEW",
					"stopPrice": stopPrice,
				}
				
				if price != "" {
					response["price"] = price
				}
				
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()
			
			api := NewBinanceFuturesAPI("test_key", "test_secret", false)
			api.baseURL = server.URL
			
			result, err := api.SetTPSL(tt.params)
			if err != nil {
				t.Fatalf("SetTPSL failed: %v", err)
			}
			
			// 응답 검증
			if result["symbol"] != tt.wantSymbol {
				t.Errorf("Expected symbol %s in response, got %v", tt.wantSymbol, result["symbol"])
			}
			
			if result["type"] != tt.wantType {
				t.Errorf("Expected type %s in response, got %v", tt.wantType, result["type"])
			}
			
			if result["status"] != "NEW" {
				t.Errorf("Expected status NEW, got %v", result["status"])
			}
		})
	}
}

func TestAPIErrorHandling(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		responseBody   string
		expectedError  bool
		errorSubstring string
	}{
		{
			name:           "400 Bad Request",
			statusCode:     http.StatusBadRequest,
			responseBody:   `{"code":-1102,"msg":"Mandatory parameter 'symbol' was not sent"}`,
			expectedError:  true,
			errorSubstring: "400",
		},
		{
			name:           "401 Unauthorized",
			statusCode:     http.StatusUnauthorized,
			responseBody:   `{"code":-2015,"msg":"Invalid API-key"}`,
			expectedError:  true,
			errorSubstring: "401",
		},
		{
			name:           "429 Rate Limit",
			statusCode:     http.StatusTooManyRequests,
			responseBody:   `{"code":-1003,"msg":"Too many requests"}`,
			expectedError:  true,
			errorSubstring: "429",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock 서버 - 에러 응답
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()
			
			api := NewBinanceFuturesAPI("test_key", "test_secret", false)
			api.baseURL = server.URL
			
			params := url.Values{}
			params.Set("symbol", "XRPUSDT")
			
			_, err := api.doRequest("GET", "/fapi/v1/exchangeInfo", params, false)
			
			if tt.expectedError && err == nil {
				t.Error("Expected error but got nil")
			}
			
			if !tt.expectedError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
		})
	}
}
