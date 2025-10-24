package binance

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"woungbe.updateclaude/config"
)

func TestNewBinanceFuturesAPI(t *testing.T) {

	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	apiKey := config.BinanceAPIKey
	apiSecret := config.BinanceAPISecret
	testnet := config.BinanceTestnet

	tests := []struct {
		name        string
		apiKey      string
		apiSecret   string
		testnet     bool
		expectedURL string
	}{
		{
			name:        "메인넷",
			apiKey:      apiKey,
			apiSecret:   apiSecret,
			testnet:     testnet,
			expectedURL: "https://fapi.binance.com",
		},
		{
			name:        "테스트넷",
			apiKey:      apiKey,
			apiSecret:   apiSecret,
			testnet:     testnet,
			expectedURL: "https://testnet.binancefuture.com",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := NewBinanceFuturesAPI(tt.apiKey, tt.apiSecret, tt.testnet)
			
			if api.apiKey != tt.apiKey {
				t.Errorf("Expected API key '%s', got '%s'", tt.apiKey, api.apiKey)
			}
			
			if api.apiSecret != tt.apiSecret {
				t.Errorf("Expected API secret '%s', got '%s'", tt.apiSecret, api.apiSecret)
			}
			
			if api.baseURL != tt.expectedURL {
				t.Errorf("Expected base URL '%s', got '%s'", tt.expectedURL, api.baseURL)
			}
			
			if api.client == nil {
				t.Error("Expected HTTP client to be initialized")
			}
			
			if api.client.Timeout != 10*time.Second {
				t.Errorf("Expected timeout 10s, got %v", api.client.Timeout)
			}
		})
	}
}

func TestSignature(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	apiKey := config.BinanceAPIKey
	apiSecret := config.BinanceAPISecret
	testnet := config.BinanceTestnet
	api := NewBinanceFuturesAPI(apiKey, apiSecret, testnet)
	
	tests := []struct {
		name        string
		queryString string
		expected    string
	}{
		{
			name:        "간단한 쿼리",
			queryString: "symbol=BTCUSDT&side=BUY",
			expected:    "c8db56825ae71d6d79447849e617115f4a920fa2acdcab2b053c4b2838bd6b71",
		},
		{
			name:        "빈 문자열",
			queryString: "",
			expected:    "f9e66e179b6747ae54108f82f8ade8b3c25d76fd30afde6c395822c530196169",
		},
		{
			name:        "복잡한 쿼리",
			queryString: "symbol=LTCBTC&side=BUY&type=LIMIT&timeInForce=GTC&quantity=1&price=0.1&recvWindow=5000&timestamp=1499827319559",
			expected:    "0fd168b8ddb4876a0358a8d14d0c9f3da0e9b20c5d52b2a00fcf7d1c602f9a77",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signature := api.signature(tt.queryString)
			
			// 서명이 생성되었는지 확인
			if len(signature) != 64 {
				t.Errorf("Expected signature length 64, got %d", len(signature))
			}
			
			// HMAC 서명은 항상 소문자 16진수
			for _, c := range signature {
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
					t.Errorf("Invalid character in signature: %c", c)
				}
			}
		})
	}
}

func TestDoRequestParamsBuilding(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	apiKey := config.BinanceAPIKey
	apiSecret := config.BinanceAPISecret
	testnet := config.BinanceTestnet
	api := NewBinanceFuturesAPI(apiKey, apiSecret, testnet)
	
	tests := []struct {
		name          string
		method        string
		endpoint      string
		params        url.Values
		signed        bool
		shouldContain []string
	}{
		{
			name:     "GET 요청 unsigned",
			method:   "GET",
			endpoint: "/fapi/v1/exchangeInfo",
			params: url.Values{
				"symbol": []string{"XRPUSDT"},
			},
			signed:        false,
			shouldContain: []string{"symbol=XRPUSDT"},
		},
		{
			name:     "POST 요청 signed",
			method:   "POST",
			endpoint: "/fapi/v1/order",
			params: url.Values{
				"symbol":   []string{"XRPUSDT"},
				"side":     []string{"BUY"},
				"type":     []string{"MARKET"},
				"quantity": []string{"20"},
			},
			signed:        true,
			shouldContain: []string{"timestamp", "signature"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// signed 요청의 경우 타임스탬프와 서명이 추가되는지 확인
			if tt.signed {
				timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
				tt.params.Set("timestamp", timestamp)
				signature := api.signature(tt.params.Encode())
				
				if len(signature) != 64 {
					t.Errorf("Expected signature length 64, got %d", len(signature))
				}
			}
			
			// 파라미터가 올바르게 인코딩되는지 확인
			for _, should := range tt.shouldContain {
				if tt.signed && (should == "timestamp" || should == "signature") {
					// 동적으로 생성되므로 존재만 확인
					if !tt.params.Has(should) {
						t.Errorf("Expected params to contain '%s'", should)
					}
				}
			}
		})
	}
}

func TestOrderParamsValidation(t *testing.T) {
	tests := []struct {
		name   string
		params OrderParams
		valid  bool
	}{
		{
			name: "유효한 시장가 주문",
			params: OrderParams{
				Symbol:   "XRPUSDT",
				Side:     "BUY",
				Quantity: 0.001,
			},
			valid: true,
		},
		{
			name: "유효한 스탑 주문",
			params: OrderParams{
				Symbol:       "BTCUSDT",
				PositionSide: "LONG",
				Side:         "SELL",
				Type:         "STOP_MARKET",
				Quantity:     0.001,
				StopPrice:    50000.0,
			},
			valid: true,
		},
		{
			name: "유효한 시장가 매도 주문",
			params: OrderParams{
				Symbol:       "ETHUSDT",
				PositionSide: "SHORT",
				Side:         "SELL",
				Quantity:     0.01,
			},
			valid: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.params.Symbol == "" {
				t.Error("Symbol should not be empty")
			}
			
			if tt.params.Side != "BUY" && tt.params.Side != "SELL" {
				t.Errorf("Invalid side: %s", tt.params.Side)
			}
			
			if tt.params.Quantity <= 0 {
				t.Error("Quantity must be positive")
			}
		})
	}
}

func TestTPSLParamsValidation(t *testing.T) {
	tests := []struct {
		name   string
		params TPSLParams
		valid  bool
	}{
		{
			name: "유효한 TP 주문",
			params: TPSLParams{
				Symbol:        "BTCUSDT",
				PositionSide:  "LONG",
				Side:          "SELL",
				Type:          "TAKE_PROFIT_MARKET",
				StopPrice:     51000.0,
				ClosePosition: true,
				WorkingType:   "MARK_PRICE",
			},
			valid: true,
		},
		{
			name: "유효한 SL 주문",
			params: TPSLParams{
				Symbol:        "BTCUSDT",
				PositionSide:  "LONG",
				Side:          "SELL",
				Type:          "STOP_MARKET",
				StopPrice:     48000.0,
				ClosePosition: true,
				WorkingType:   "MARK_PRICE",
			},
			valid: true,
		},
		{
			name: "SHORT 포지션 TP 주문",
			params: TPSLParams{
				Symbol:        "ETHUSDT",
				PositionSide:  "SHORT",
				Side:          "BUY",
				Type:          "TAKE_PROFIT_MARKET",
				StopPrice:     2900.0,
				ClosePosition: true,
				WorkingType:   "MARK_PRICE",
			},
			valid: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.params.Symbol == "" {
				t.Error("Symbol should not be empty")
			}
			
			if tt.params.Side != "BUY" && tt.params.Side != "SELL" {
				t.Errorf("Invalid side: %s", tt.params.Side)
			}
			
			if tt.params.StopPrice <= 0 {
				t.Error("StopPrice must be positive")
			}
			
			if tt.params.PositionSide != "LONG" && tt.params.PositionSide != "SHORT" {
				t.Errorf("Invalid positionSide: %s", tt.params.PositionSide)
			}
		})
	}
}

func TestMarketInfoStructure(t *testing.T) {
	info := MarketInfo{
		Symbol:            "BTCUSDT",
		MinQty:            0.001,
		MaxQty:            1000.0,
		StepSize:          0.001,
		MinNotional:       5.0,
		PricePrecision:    2,
		QuantityPrecision: 3,
		TickSize:          0.01,
	}
	
	tests := []struct {
		name     string
		field    string
		expected interface{}
		actual   interface{}
	}{
		{"Symbol", "symbol", "BTCUSDT", info.Symbol},
		{"MinQty", "minQty", 0.001, info.MinQty},
		{"MaxQty", "maxQty", 1000.0, info.MaxQty},
		{"StepSize", "stepSize", 0.001, info.StepSize},
		{"MinNotional", "minNotional", 5.0, info.MinNotional},
		{"PricePrecision", "pricePrecision", 2, info.PricePrecision},
		{"QuantityPrecision", "quantityPrecision", 3, info.QuantityPrecision},
		{"TickSize", "tickSize", 0.01, info.TickSize},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.actual != tt.expected {
				t.Errorf("Expected %s %v, got %v", tt.field, tt.expected, tt.actual)
			}
		})
	}
}

func TestMarketInfoValidation(t *testing.T) {
	tests := []struct {
		name     string
		info     MarketInfo
		quantity float64
		valid    bool
	}{
		{
			name: "유효한 수량",
			info: MarketInfo{
				MinQty:   0.001,
				MaxQty:   1000.0,
				StepSize: 0.001,
			},
			quantity: 0.5,
			valid:    true,
		},
		{
			name: "최소 수량 미만",
			info: MarketInfo{
				MinQty:   0.001,
				MaxQty:   1000.0,
				StepSize: 0.001,
			},
			quantity: 0.0005,
			valid:    false,
		},
		{
			name: "최대 수량 초과",
			info: MarketInfo{
				MinQty:   0.001,
				MaxQty:   1000.0,
				StepSize: 0.001,
			},
			quantity: 1500.0,
			valid:    false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.quantity >= tt.info.MinQty && tt.quantity <= tt.info.MaxQty
			
			if isValid != tt.valid {
				t.Errorf("Expected validity %v, got %v for quantity %.8f", tt.valid, isValid, tt.quantity)
			}
		})
	}
}

func TestURLValuesBuildingForMarketOrder(t *testing.T) {
	params := OrderParams{
		Symbol:       "BTCUSDT",
		PositionSide: "LONG",
		Side:         "BUY",
		Quantity:     0.001,
	}
	
	urlParams := url.Values{}
	urlParams.Set("symbol", params.Symbol)
	urlParams.Set("side", params.Side)
	urlParams.Set("type", "MARKET")
	urlParams.Set("quantity", strconv.FormatFloat(params.Quantity, 'f', -1, 64))
	urlParams.Set("positionSide", params.PositionSide)
	
	// 검증
	if urlParams.Get("symbol") != "BTCUSDT" {
		t.Errorf("Expected symbol BTCUSDT, got %s", urlParams.Get("symbol"))
	}
	
	if urlParams.Get("side") != "BUY" {
		t.Errorf("Expected side BUY, got %s", urlParams.Get("side"))
	}
	
	if urlParams.Get("type") != "MARKET" {
		t.Errorf("Expected type MARKET, got %s", urlParams.Get("type"))
	}
	
	if urlParams.Get("positionSide") != "LONG" {
		t.Errorf("Expected positionSide LONG, got %s", urlParams.Get("positionSide"))
	}
}

func TestURLValuesBuildingForStopOrder(t *testing.T) {
	params := OrderParams{
		Symbol:       "XRPUSDT",
		Side:         "BUY",
		PositionSide: "LONG",
		Type:         "STOP_MARKET",
		Quantity:     0.001,
		StopPrice:    48000.0,
	}
	
	urlParams := url.Values{}
	urlParams.Set("symbol", params.Symbol)
	urlParams.Set("side", params.Side)
	if params.PositionSide != "" {
		urlParams.Set("positionSide", params.PositionSide)
	}
	urlParams.Set("type", "STOP_MARKET")
	urlParams.Set("stopPrice", strconv.FormatFloat(params.StopPrice, 'f', -1, 64))
	urlParams.Set("quantity", strconv.FormatFloat(params.Quantity, 'f', -1, 64))
	
	// 검증
	if urlParams.Get("type") != "STOP_MARKET" {
		t.Errorf("Expected type STOP_MARKET, got %s", urlParams.Get("type"))
	}
	
	if urlParams.Get("stopPrice") != "48000" {
		t.Errorf("Expected stopPrice 48000, got %s", urlParams.Get("stopPrice"))
	}
}

func TestURLValuesBuildingForTPSL(t *testing.T) {
	params := TPSLParams{
		Symbol:        "XRPUSDT",
		PositionSide:  "LONG",
		Side:          "SELL",
		Type:          "TAKE_PROFIT_MARKET",
		StopPrice:     51000.0,
		ClosePosition: true,
		WorkingType:   "MARK_PRICE",
	}
	
	urlParams := url.Values{}
	urlParams.Set("symbol", params.Symbol)
	urlParams.Set("side", params.Side)
	urlParams.Set("type", params.Type)
	urlParams.Set("stopPrice", strconv.FormatFloat(params.StopPrice, 'f', -1, 64))
	urlParams.Set("positionSide", params.PositionSide)
	urlParams.Set("closePosition", strconv.FormatBool(params.ClosePosition))
	urlParams.Set("workingType", params.WorkingType)
	
	// 검증
	if urlParams.Get("type") != "TAKE_PROFIT_MARKET" {
		t.Errorf("Expected type TAKE_PROFIT_MARKET, got %s", urlParams.Get("type"))
	}
	
	if urlParams.Get("stopPrice") != "51000" {
		t.Errorf("Expected stopPrice 51000, got %s", urlParams.Get("stopPrice"))
	}
	
	if urlParams.Get("positionSide") != "LONG" {
		t.Errorf("Expected positionSide LONG, got %s", urlParams.Get("positionSide"))
	}
	
	if urlParams.Get("closePosition") != "true" {
		t.Errorf("Expected closePosition true, got %s", urlParams.Get("closePosition"))
	}
}

func TestLeverageValidation(t *testing.T) {
	tests := []struct {
		name     string
		leverage int
		valid    bool
	}{
		{"레버리지 1배", 1, true},
		{"레버리지 20배", 20, true},
		{"레버리지 125배", 125, true},
		{"레버리지 0배 (무효)", 0, false},
		{"레버리지 음수 (무효)", -10, false},
		{"레버리지 126배 (초과)", 126, false},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.leverage >= 1 && tt.leverage <= 125
			
			if isValid != tt.valid {
				t.Errorf("Expected validity %v for leverage %d", tt.valid, tt.leverage)
			}
		})
	}
}

// TestCancelAllOpenOrders CancelAllOpenOrders 함수 테스트
func TestCancelOrder(t *testing.T) {
	config, err := config.LoadConfig()

	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)

	// 테스트 실행
	err = api.CancelAllOpenOrders("XRPUSDT")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

