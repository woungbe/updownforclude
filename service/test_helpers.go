package service

// MarketInfo는 테스트를 위해 binance 패키지 대신 여기서 정의
type MarketInfo struct {
	Symbol             string
	MinQty             float64
	MaxQty             float64
	StepSize           float64
	MinNotional        float64
	PricePrecision     int
	QuantityPrecision  int
	TickSize           float64
}
