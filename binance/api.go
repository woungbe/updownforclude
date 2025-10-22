package binance

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type BinanceFuturesAPI struct {
	apiKey    string
	apiSecret string
	baseURL   string
	client    *http.Client
}

type MarketInfo struct {
	Symbol             string  `json:"symbol"`
	MinQty             float64 `json:"minQty"`
	MaxQty             float64 `json:"maxQty"`
	StepSize           float64 `json:"stepSize"`
	MinNotional        float64 `json:"minNotional"`
	PricePrecision     int     `json:"pricePrecision"`
	QuantityPrecision  int     `json:"quantityPrecision"`
	TickSize           float64 `json:"tickSize"`
}

type OrderParams struct {
	Symbol       string
	PositionSide string  // "LONG" (롱 포지션), "SHORT" (숏 포지션) - Hedge Mode 전용
	Side         string  // "BUY" or "SELL"
	Quantity     float64
	Price        float64 // 옵션: 지정가 주문시
	StopPrice    float64 // 옵션: 스탑 주문시
	ReduceOnly   bool
}

type TPSLParams struct {
	Symbol       string
	PositionSide string  // "LONG" (롱 포지션), "SHORT" (숏 포지션) - Hedge Mode 전용
	Side         string  // "BUY" or "SELL"
	StopPrice    float64
	Price        float64 // 옵션: 지정가 스탑시
	Quantity     float64
}

// NewBinanceFuturesAPI 새로운 API 클라이언트 생성
func NewBinanceFuturesAPI(apiKey, apiSecret string, testnet bool) *BinanceFuturesAPI {
	baseURL := "https://fapi.binance.com"
	if testnet {
		baseURL = "https://testnet.binancefuture.com"
	}

	return &BinanceFuturesAPI{
		apiKey:    apiKey,
		apiSecret: apiSecret,
		baseURL:   baseURL,
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

// signature HMAC SHA256 서명 생성
func (b *BinanceFuturesAPI) signature(queryString string) string {
	fmt.Println("b.apiSecret", b.apiSecret)
	mac := hmac.New(sha256.New, []byte(b.apiSecret))
	mac.Write([]byte(queryString))
	return hex.EncodeToString(mac.Sum(nil))
}

// doRequest HTTP 요청 실행
func (b *BinanceFuturesAPI) doRequest(method, endpoint string, params url.Values, signed bool) ([]byte, error) {
	baseURL := b.baseURL + endpoint

	// 공통 헤더 준비
	var (
		fullURL  = baseURL
		bodyStr  string
		reqBody  io.Reader
	)

	// ----- 서명 파트 -----
	if signed {
		// 필수 파라미터
		params.Set("timestamp", fmt.Sprintf("%d", time.Now().UnixMilli()))
		if _, ok := params["recvWindow"]; !ok {
			params.Set("recvWindow", "5000")
		}

		// 1) 서명대상 문자열 (signature 제외)
		baseQuery := params.Encode()

		// 2) 시그니처 계산
		sig := b.signature(baseQuery)

		// 3) 요청에 붙이기 (메서드에 따라 위치 다름)
		switch method {
		case http.MethodGet, http.MethodDelete:
			fullURL = baseURL + "?" + baseQuery + "&signature=" + sig
		default: // POST, PUT 등 x-www-form-urlencoded 바디
			bodyStr = baseQuery + "&signature=" + sig
			reqBody = strings.NewReader(bodyStr)
		}
	} else {
		// 비서명 요청
		if (method == http.MethodGet || method == http.MethodDelete) && len(params) > 0 {
			fullURL = baseURL + "?" + params.Encode()
		} else if method != http.MethodGet && method != http.MethodDelete && len(params) > 0 {
			bodyStr = params.Encode()
			reqBody = strings.NewReader(bodyStr)
		}
	}

	// ----- 요청 생성 -----
	req, err := http.NewRequest(method, fullURL, reqBody)
	if err != nil {
		return nil, err
	}
	if signed {
		req.Header.Set("X-MBX-APIKEY", b.apiKey)
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	// 디버그 출력
	fmt.Println("[BINANCE] URL :", fullURL)
	if bodyStr != "" {
		fmt.Println("[BINANCE] BODY:", bodyStr)
	}

	// ----- 전송 -----
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}
	return body, nil
}


// GetMarketInfo 심볼의 마켓 정보 가져오기
func (b *BinanceFuturesAPI) GetMarketInfo(symbol string) (*MarketInfo, error) {
	params := url.Values{}
	params.Set("symbol", symbol)

	body, err := b.doRequest("GET", "/fapi/v1/exchangeInfo", params, false)
	if err != nil {
		return nil, err
	}

	var response struct {
		Symbols []struct {
			Symbol  string `json:"symbol"`
			Filters []struct {
				FilterType  string `json:"filterType"`
				MinQty      string `json:"minQty,omitempty"`
				MaxQty      string `json:"maxQty,omitempty"`
				StepSize    string `json:"stepSize,omitempty"`
				MinNotional string `json:"notional,omitempty"`
				TickSize    string `json:"tickSize,omitempty"`
			} `json:"filters"`
			PricePrecision    int `json:"pricePrecision"`
			QuantityPrecision int `json:"quantityPrecision"`
		} `json:"symbols"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	for _, s := range response.Symbols {
		if s.Symbol == symbol {
			info := &MarketInfo{
				Symbol:            symbol,
				PricePrecision:    s.PricePrecision,
				QuantityPrecision: s.QuantityPrecision,
			}

			for _, filter := range s.Filters {
				switch filter.FilterType {
				case "LOT_SIZE":
					info.MinQty, _ = strconv.ParseFloat(filter.MinQty, 64)
					info.MaxQty, _ = strconv.ParseFloat(filter.MaxQty, 64)
					info.StepSize, _ = strconv.ParseFloat(filter.StepSize, 64)
				case "MIN_NOTIONAL":
					info.MinNotional, _ = strconv.ParseFloat(filter.MinNotional, 64)
				case "PRICE_FILTER":
					info.TickSize, _ = strconv.ParseFloat(filter.TickSize, 64)
				}
			}

			return info, nil
		}
	}

	return nil, fmt.Errorf("symbol not found: %s", symbol)
}

// SetLeverage 레버리지 설정
func (b *BinanceFuturesAPI) SetLeverage(symbol string, leverage int) error {
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("leverage", strconv.Itoa(leverage))

	_, err := b.doRequest("POST", "/fapi/v1/leverage", params, true)
	return err
}

// MarketOrder 시장가 주문 (Hedge Mode 전용)
func (b *BinanceFuturesAPI) MarketOrder(params OrderParams) (map[string]interface{}, error) {
	// Hedge Mode 검증
	if params.PositionSide != "LONG" && params.PositionSide != "SHORT" {
		return nil, fmt.Errorf("invalid positionSide: %s (must be LONG or SHORT for Hedge Mode)", params.PositionSide)
	}

	urlParams := url.Values{}
	urlParams.Set("symbol", params.Symbol)
	urlParams.Set("side", params.Side)
	urlParams.Set("type", "MARKET")
	urlParams.Set("quantity", strconv.FormatFloat(params.Quantity, 'f', -1, 64))
	urlParams.Set("positionSide", params.PositionSide)

	if params.ReduceOnly {
		urlParams.Set("reduceOnly", "true")
	}

	body, err := b.doRequest("POST", "/fapi/v1/order", urlParams, true)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// StopMarketOrder 스탑 시장가 주문 (Hedge Mode 전용)
func (b *BinanceFuturesAPI) StopMarketOrder(params OrderParams) (map[string]interface{}, error) {
	// Hedge Mode 검증
	if params.PositionSide != "LONG" && params.PositionSide != "SHORT" {
		return nil, fmt.Errorf("invalid positionSide: %s (must be LONG or SHORT for Hedge Mode)", params.PositionSide)
	}

	urlParams := url.Values{}
	urlParams.Set("symbol", params.Symbol)
	urlParams.Set("side", params.Side)
	urlParams.Set("type", "STOP_MARKET")
	urlParams.Set("stopPrice", strconv.FormatFloat(params.StopPrice, 'f', -1, 64))
	urlParams.Set("quantity", strconv.FormatFloat(params.Quantity, 'f', -1, 64))
	urlParams.Set("positionSide", params.PositionSide)

	if params.ReduceOnly {
		urlParams.Set("reduceOnly", "true")
	}

	body, err := b.doRequest("POST", "/fapi/v1/order", urlParams, true)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// SetTPSL TP/SL 주문 (Take Profit / Stop Loss) - Hedge Mode 전용
func (b *BinanceFuturesAPI) SetTPSL(params TPSLParams) (map[string]interface{}, error) {
	// Hedge Mode 검증
	if params.PositionSide != "LONG" && params.PositionSide != "SHORT" {
		return nil, fmt.Errorf("invalid positionSide: %s (must be LONG or SHORT for Hedge Mode)", params.PositionSide)
	}

	urlParams := url.Values{}
	urlParams.Set("symbol", params.Symbol)
	urlParams.Set("side", params.Side)
	urlParams.Set("type", "TAKE_PROFIT_MARKET")
	urlParams.Set("stopPrice", strconv.FormatFloat(params.StopPrice, 'f', -1, 64))
	urlParams.Set("quantity", strconv.FormatFloat(params.Quantity, 'f', -1, 64))
	urlParams.Set("reduceOnly", "true")
	urlParams.Set("positionSide", params.PositionSide)

	if params.Price > 0 {
		urlParams.Set("type", "TAKE_PROFIT")
		urlParams.Set("price", strconv.FormatFloat(params.Price, 'f', -1, 64))
	}

	body, err := b.doRequest("POST", "/fapi/v1/order", urlParams, true)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}
