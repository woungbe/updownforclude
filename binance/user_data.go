package binance

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// UserBalance 유저 잔고 정보
type UserBalance struct {
	Asset              string  `json:"asset"`
	Balance            float64 `json:"balance,string"`
	AvailableBalance   float64 `json:"availableBalance,string"`
	CrossWalletBalance float64 `json:"crossWalletBalance,string"`
	CrossUnPnl         float64 `json:"crossUnPnl,string"`
	MaxWithdrawAmount  float64 `json:"maxWithdrawAmount,string"`
}

// UserPosition 유저 포지션 정보
type UserPosition struct {
	Symbol           string  `json:"symbol"`
	PositionSide     string  `json:"positionSide"`
	PositionAmt      float64 `json:"positionAmt,string"`
	EntryPrice       float64 `json:"entryPrice,string"`
	MarkPrice        float64 `json:"markPrice,string"`
	UnRealizedProfit float64 `json:"unRealizedProfit,string"`
	LiquidationPrice float64 `json:"liquidationPrice,string"`
	Leverage         int     `json:"leverage,string"`
	MarginType       string  `json:"marginType"`
	IsolatedMargin   float64 `json:"isolatedMargin,string"`
	Notional         float64 `json:"notional,string"`
	UpdateTime       int64   `json:"updateTime"`
}

// UserOpenOrder 유저 미체결 주문 정보
type UserOpenOrder struct {
	OrderId       int64   `json:"orderId"`
	Symbol        string  `json:"symbol"`
	Status        string  `json:"status"`
	ClientOrderId string  `json:"clientOrderId"`
	Price         float64 `json:"price,string"`
	AvgPrice      float64 `json:"avgPrice,string"`
	OrigQty       float64 `json:"origQty,string"`
	ExecutedQty   float64 `json:"executedQty,string"`
	CumQty        float64 `json:"cumQty,string"`
	CumQuote      float64 `json:"cumQuote,string"`
	TimeInForce   string  `json:"timeInForce"`
	Type          string  `json:"type"`
	ReduceOnly    bool    `json:"reduceOnly"`
	ClosePosition bool    `json:"closePosition"`
	Side          string  `json:"side"`
	PositionSide  string  `json:"positionSide"`
	StopPrice     float64 `json:"stopPrice,string"`
	WorkingType   string  `json:"workingType"`
	OrigType      string  `json:"origType"`
	Time          int64   `json:"time"`
	UpdateTime    int64   `json:"updateTime"`
}

// UserLeverage 심볼별 레버리지 정보
type UserLeverage struct {
	Symbol       string `json:"symbol"`
	Leverage     int    `json:"leverage"`
	MaxNotional  string `json:"maxNotionalValue"`
}

// ListenKeyResponse 리슨 키 응답
type ListenKeyResponse struct {
	ListenKey string `json:"listenKey"`
}

// GetListenKey 유저 데이터 스트림을 위한 리슨 키 가져오기
func (b *BinanceFuturesAPI) GetListenKey() (string, error) {
	params := url.Values{}
	
	body, err := b.doRequest("POST", "/fapi/v1/listenKey", params, true)
	if err != nil {
		return "", err
	}
	
	var response ListenKeyResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", err
	}
	
	return response.ListenKey, nil
}

// KeepAliveListenKey 리슨 키 연장 (60분마다 호출 필요)
func (b *BinanceFuturesAPI) KeepAliveListenKey() error {
	params := url.Values{}
	
	_, err := b.doRequest("PUT", "/fapi/v1/listenKey", params, true)
	return err
}

// CloseListenKey 리슨 키 닫기
func (b *BinanceFuturesAPI) CloseListenKey() error {
	params := url.Values{}
	
	_, err := b.doRequest("DELETE", "/fapi/v1/listenKey", params, true)
	return err
}

// GetBalance 계정 잔고 조회
func (b *BinanceFuturesAPI) GetBalance() ([]UserBalance, error) {
	params := url.Values{}
	
	body, err := b.doRequest("GET", "/fapi/v2/balance", params, true)
	if err != nil {
		return nil, err
	}
	
	var balances []UserBalance
	if err := json.Unmarshal(body, &balances); err != nil {
		return nil, err
	}
	
	return balances, nil
}

// GetUSDTBalance USDT 잔고만 조회
func (b *BinanceFuturesAPI) GetUSDTBalance() (*UserBalance, error) {
	balances, err := b.GetBalance()
	if err != nil {
		return nil, err
	}
	
	for _, balance := range balances {
		if balance.Asset == "USDT" {
			return &balance, nil
		}
	}
	
	return nil, fmt.Errorf("USDT balance not found")
}

// GetPositions 모든 포지션 조회
func (b *BinanceFuturesAPI) GetPositions() ([]UserPosition, error) {
	params := url.Values{}
	
	body, err := b.doRequest("GET", "/fapi/v2/positionRisk", params, true)
	if err != nil {
		return nil, err
	}
	
	var positions []UserPosition
	if err := json.Unmarshal(body, &positions); err != nil {
		return nil, err
	}
	
	return positions, nil
}

// GetPosition 특정 심볼의 포지션 조회
func (b *BinanceFuturesAPI) GetPosition(symbol string) ([]*UserPosition, error) {
	positions, err := b.GetPositions()
	if err != nil {
		return nil, err
	}

	var matchingPositions []*UserPosition
	for _, position := range positions {
		if position.Symbol == symbol && position.PositionAmt != 0 {
			pos := position // 루프 변수 주소 이슈 방지
			matchingPositions = append(matchingPositions, &pos)
		}
	}

	if len(matchingPositions) == 0 {
		return nil, fmt.Errorf("no open position found for symbol: %s", symbol)
	}

	return matchingPositions, nil
}

// // GetOpenOrders 모든 미체결 주문 조회
// func (b *BinanceFuturesAPI) GetOpenOrders(symbol string) ([]*OpenOrder, error) {
// 	params := url.Values{}
// 	if symbol != "" {
// 		params.Set("symbol", symbol)
// 	}
	
// 	body, err := b.doRequest("GET", "/fapi/v1/openOrders", params, true)
// 	if err != nil {
// 		return nil, err
// 	}
	
// 	var orders []*OpenOrder
// 	if err := json.Unmarshal(body, &orders); err != nil {
// 		return nil, err
// 	}
	
// 	return orders, nil
// }

// GetAllOpenOrders 전체 심볼의 미체결 주문 조회
func (b *BinanceFuturesAPI) GetAllOpenOrders() ([]OpenOrder, error) {
	return b.GetOpenOrders("")
}

// GetSymbolLeverage 특정 심볼의 레버리지 조회
func (b *BinanceFuturesAPI) GetSymbolLeverage(symbol string) (*UserLeverage, error) {
	positions, err := b.GetPositions()
	if err != nil {
		return nil, err
	}
	
	for _, position := range positions {
		if position.Symbol == symbol {
			return &UserLeverage{
				Symbol:   position.Symbol,
				Leverage: position.Leverage,
			}, nil
		}
	}
	
	return nil, fmt.Errorf("symbol not found: %s", symbol)
}

// CancelOrder 주문 취소
func (b *BinanceFuturesAPI) CancelOrder(symbol string, orderId int64) error {
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("orderId", strconv.FormatInt(orderId, 10))
	
	_, err := b.doRequest("DELETE", "/fapi/v1/order", params, true)
	return err
}

// CancelAllOpenOrders 특정 심볼의 모든 미체결 주문 취소
// func (b *BinanceFuturesAPI) CancelAllOpenOrders(symbol string) error {
// 	params := url.Values{}
// 	params.Set("symbol", symbol)
	
// 	_, err := b.doRequest("DELETE", "/fapi/v1/allOpenOrders", params, true)
// 	return err
// }

// GetAccountInfo 계정 정보 조회 (잔고 + 포지션 통합)
// func (b *BinanceFuturesAPI) GetAccountInfo() (map[string]interface{}, error) {
// 	params := url.Values{}
	
// 	body, err := b.doRequest("GET", "/fapi/v2/account", params, true)
// 	if err != nil {
// 		return nil, err
// 	}
	
// 	var account map[string]interface{}
// 	if err := json.Unmarshal(body, &account); err != nil {
// 		return nil, err
// 	}
	
// 	return account, nil
// }

// HasOpenPosition 특정 심볼에 열린 포지션이 있는지 확인
func (b *BinanceFuturesAPI) HasOpenPosition(symbol string) (bool, error) {
	position, err := b.GetPosition(symbol)
	if err != nil {
		if err.Error() == fmt.Sprintf("no open position found for symbol: %s", symbol) {
			return false, nil
		}
		return false, err
	}
	
	return len(position) > 0, nil
}

// GetPositionSummary 포지션 요약 정보 (간단한 출력용)
func (b *BinanceFuturesAPI) GetPositionSummary(symbol string) (string, error) {
	position, err := b.GetPosition(symbol)
	if err != nil {
		return "", err
	}
	
	pnl := position[0].UnRealizedProfit
	pnlPct := 0.0
	if position[0].EntryPrice != 0 {
		pnlPct = (pnl / (position[0].EntryPrice * position[0].PositionAmt)) * 100
	}
	
	side := "LONG"
	if position[0].PositionAmt < 0 {
		side = "SHORT"
	}
	
	summary := fmt.Sprintf(
		"Symbol: %s | Side: %s | Amount: %.8f | Entry: %.4f | Mark: %.4f | PnL: %.2f USDT (%.2f%%) | Leverage: %dx",
		position[0].Symbol,
		side,
		position[0].PositionAmt,
		position[0].EntryPrice,
		position[0].MarkPrice,
		pnl,
		pnlPct,
		position[0].Leverage,
	)
	
	return summary, nil
}
