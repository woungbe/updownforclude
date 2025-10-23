//go:build real

package binance

import (
	"fmt"
	"testing"
	"time"

	"woungbe.updateclaude/config"
)

/*
실제 바이낸스 테스트넷 API를 사용하는 테스트입니다.

실행 방법:
	go test -tags=real ./binance -v

필수 환경변수:
	BINANCE_TESTNET_API_KEY=your-testnet-api-key
	BINANCE_TESTNET_API_SECRET=your-testnet-api-secret

테스트넷 API 키 발급:
	https://testnet.binancefuture.com/

주의사항:
	- 반드시 테스트넷에서만 실행하세요
	- 실제 자금이 사용되지 않습니다
	- 테스트 전 충분한 테스트넷 USDT가 있어야 합니다
*/

const (
	testSymbol   = "XRPUSDT" // 테스트용 심볼
	testLeverage = 10        // 테스트용 레버리지
	minOrderQty  = 10.0      // XRP 최소 주문 수량 (약 $5~$10)
)

// getTestAPI 테스트용 API 클라이언트 생성
func getTestAPI(t *testing.T) *BinanceFuturesAPI {

	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig 실패: %v", err)
	}
	
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet) // testnet = true
	
	t.Logf("✅ 테스트넷 API 연결 성공")
	t.Logf("   Base URL: %s", api.baseURL)
	
	return api
}

// setupTestEnvironment 테스트 환경 설정
func setupTestEnvironment(t *testing.T, api *BinanceFuturesAPI) {
	// 레버리지 설정
	err := api.SetLeverage(testSymbol, testLeverage)
	if err != nil {
		t.Logf("⚠️  레버리지 설정 실패 (무시 가능): %v", err)
	} else {
		t.Logf("✅ 레버리지 설정: %dx", testLeverage)
	}
	
	// 마켓 정보 조회
	info, err := api.GetMarketInfo(testSymbol)
	if err != nil {
		t.Fatalf("❌ 마켓 정보 조회 실패: %v", err)
	}
	
	t.Logf("✅ 마켓 정보:")
	t.Logf("   Symbol: %s", info.Symbol)
	t.Logf("   MinQty: %.2f", info.MinQty)
	t.Logf("   StepSize: %.2f", info.StepSize)
	t.Logf("   TickSize: %.2f", info.TickSize)
}

// TestRealGetMarketInfo 실제 마켓 정보 조회 테스트
func TestRealGetMarketInfo(t *testing.T) {
	api := getTestAPI(t)
	
	t.Logf("\n🔍 마켓 정보 조회 테스트 시작: %s", testSymbol)
	
	info, err := api.GetMarketInfo(testSymbol)
	if err != nil {
		t.Fatalf("❌ 마켓 정보 조회 실패: %v", err)
	}
	
	// 검증
	if info.Symbol != testSymbol {
		t.Errorf("❌ 심볼 불일치: expected %s, got %s", testSymbol, info.Symbol)
	}
	
	if info.MinQty <= 0 {
		t.Errorf("❌ MinQty가 0 이하: %.8f", info.MinQty)
	}
	
	if info.StepSize <= 0 {
		t.Errorf("❌ StepSize가 0 이하: %.8f", info.StepSize)
	}
	
	t.Logf("\n✅ 마켓 정보 조회 성공:")
	t.Logf("   Symbol: %s", info.Symbol)
	t.Logf("   MinQty: %.2f", info.MinQty)
	t.Logf("   MaxQty: %.2f", info.MaxQty)
	t.Logf("   StepSize: %.2f", info.StepSize)
	t.Logf("   MinNotional: %.2f USDT", info.MinNotional)
	t.Logf("   PricePrecision: %d", info.PricePrecision)
	t.Logf("   QuantityPrecision: %d", info.QuantityPrecision)
	t.Logf("   TickSize: %.4f", info.TickSize)
}

// TestRealSetLeverage 실제 레버리지 설정 테스트
func TestRealSetLeverage(t *testing.T) {
	api := getTestAPI(t)
	
	tests := []struct {
		name     string
		leverage int
	}{
		{"레버리지 5배", 5},
		{"레버리지 10배", 10},
		{"레버리지 20배", 20},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Logf("\n🔧 레버리지 설정 테스트: %dx", tt.leverage)
			
			err := api.SetLeverage(testSymbol, tt.leverage)
			if err != nil {
				t.Fatalf("❌ 레버리지 설정 실패: %v", err)
			}
			
			t.Logf("✅ 레버리지 %dx 설정 성공", tt.leverage)
			
			// 잠시 대기
			time.Sleep(500 * time.Millisecond)
		})
	}
}

// TestRealMarketOrderBuy 실제 시장가 매수 주문 테스트
func TestRealMarketOrderBuy(t *testing.T) {
	fmt.Println("TestRealMarketOrderBuy")
	api := getTestAPI(t)
	setupTestEnvironment(t, api)
	
	quantity := minOrderQty // XRP 10개
	
	t.Logf("\n📈 시장가 매수 주문 테스트")
	t.Logf("   Symbol: %s", testSymbol)
	t.Logf("   Quantity: %.1f", quantity)
	
	// 매수 주문
	order, err := api.MarketOrder(OrderParams{
		Symbol:     testSymbol,
		PositionSide: "LONG",
		Side:     "BUY",
		Quantity: quantity,
	})
	if err != nil {
		t.Fatalf("❌ 시장가 매수 주문 실패: %v", err)
	}
	
	// 주문 결과 출력
	t.Logf("\n✅ 시장가 매수 주문 성공:")
	t.Logf("   OrderId: %v", order["orderId"])
	t.Logf("   Symbol: %v", order["symbol"])
	t.Logf("   Side: %v", order["side"])
	t.Logf("   Status: %v", order["status"])
	t.Logf("   ExecutedQty: %v", order["executedQty"])
	t.Logf("   AvgPrice: %v", order["avgPrice"])
	
	// 검증
	if order["symbol"] != testSymbol {
		t.Errorf("❌ 심볼 불일치: expected %s, got %v", testSymbol, order["symbol"])
	}
	
	if order["side"] != "BUY" {
		t.Errorf("❌ 주문 방향 불일치: expected BUY, got %v", order["side"])
	}
	
	// 포지션 정리를 위해 즉시 매도
	t.Logf("\n🧹 포지션 정리 (시장가 매도)...")
	time.Sleep(1 * time.Second)
	
	closeOrder, err := api.MarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "LONG",
		Side:         "SELL",
		Quantity:     quantity,
	})
	if err != nil {
		t.Logf("⚠️  포지션 정리 실패: %v", err)
	} else {
		t.Logf("✅ 포지션 정리 완료: OrderId=%v", closeOrder["orderId"])
	}
}

// TestRealMarketOrderSell 실제 시장가 매도 주문 테스트
func TestRealMarketOrderSell(t *testing.T) {
	api := getTestAPI(t)
	setupTestEnvironment(t, api)
	
	quantity := minOrderQty // XRP 10개
	
	t.Logf("\n📉 시장가 매도 주문 테스트")
	t.Logf("   Symbol: %s", testSymbol)
	t.Logf("   Quantity: %.1f", quantity)
	
	// 매도 주문 (숏 포지션)
	order, err := api.MarketOrder(OrderParams{
		Symbol:   testSymbol,
		Side:     "SELL",
		PositionSide: "SHORT",
		Quantity: quantity,
	})
	if err != nil {
		t.Fatalf("❌ 시장가 매도 주문 실패: %v", err)
	}
	
	// 주문 결과 출력
	t.Logf("\n✅ 시장가 매도 주문 성공:")
	t.Logf("   OrderId: %v", order["orderId"])
	t.Logf("   Symbol: %v", order["symbol"])
	t.Logf("   Side: %v", order["side"])
	t.Logf("   Status: %v", order["status"])
	t.Logf("   ExecutedQty: %v", order["executedQty"])
	t.Logf("   AvgPrice: %v", order["avgPrice"])
	
	// 검증
	if order["side"] != "SELL" {
		t.Errorf("❌ 주문 방향 불일치: expected SELL, got %v", order["side"])
	}
	
	// 포지션 정리를 위해 즉시 매수
	t.Logf("\n🧹 포지션 정리 (시장가 매수)...")
	time.Sleep(1 * time.Second)
	
	closeOrder, err := api.MarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "SHORT",
		Side:         "BUY",
		Quantity:     quantity,
	})
	if err != nil {
		t.Logf("⚠️  포지션 정리 실패: %v", err)
	} else {
		t.Logf("✅ 포지션 정리 완료: OrderId=%v", closeOrder["orderId"])
	}
}

// TestRealStopMarketOrder 실제 스탑 마켓 주문 테스트
func TestRealStopMarketOrder(t *testing.T) {
	api := getTestAPI(t)
	setupTestEnvironment(t, api)
	
	quantity := minOrderQty
	
	t.Logf("\n🛑 스탑 마켓 주문 테스트")
	
	// 먼저 롱 포지션 진입
	t.Logf("\n1️⃣  롱 포지션 진입 (시장가 매수)...")
	entryOrder, err := api.MarketOrder(OrderParams{
		Symbol:     testSymbol,
		PositionSide: "LONG",
		Side:     "BUY",
		Quantity: quantity,
	})
	if err != nil {
		t.Fatalf("❌ 진입 주문 실패: %v", err)
	}
	
	avgPrice := fmt.Sprintf("%v", entryOrder["avgPrice"])
	t.Logf("✅ 진입 완료: AvgPrice=%s", avgPrice)
	
	time.Sleep(1 * time.Second)
	
	// 현재가보다 낮은 가격에 스탑 로스 설정 (-5%)
	var stopPrice float64
	fmt.Sscanf(avgPrice, "%f", &stopPrice)
	stopPrice = stopPrice * 0.95
	
	t.Logf("\n2️⃣  스탑 마켓 주문 설정 (손절)...")
	t.Logf("   진입가: %s", avgPrice)
	t.Logf("   스탑가: %.4f (-5%%)", stopPrice)
	
	stopOrder, err := api.StopMarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "LONG",
		Side:         "SELL",
		Type:         "STOP_MARKET",
		Quantity:     quantity,
		StopPrice:    stopPrice,
		ClosePosition: true,
		WorkingType:  "MARK_PRICE",
	})
	if err != nil {
		t.Fatalf("❌ 스탑 마켓 주문 실패: %v", err)
	}
	
	t.Logf("\n✅ 스탑 마켓 주문 설정 성공:")
	t.Logf("   OrderId: %v", stopOrder["orderId"])
	t.Logf("   Type: %v", stopOrder["type"])
	t.Logf("   StopPrice: %v", stopOrder["stopPrice"])
	t.Logf("   Status: %v", stopOrder["status"])
	
	// 검증
	if stopOrder["type"] != "STOP_MARKET" {
		t.Errorf("❌ 주문 타입 불일치: expected STOP_MARKET, got %v", stopOrder["type"])
	}
	
	if stopOrder["status"] != "NEW" {
		t.Logf("⚠️  주문 상태: %v (NEW가 아님)", stopOrder["status"])
	}
	
	// 포지션 정리 (스탑 주문은 체결되지 않았으므로 직접 청산)
	t.Logf("\n🧹 포지션 정리 (시장가 매도)...")
	time.Sleep(1 * time.Second)
	
	closeOrder, err := api.MarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "LONG",
		Side:         "SELL",
		Quantity:     quantity,
	})
	if err != nil {
		t.Logf("⚠️  포지션 정리 실패: %v", err)
	} else {
		t.Logf("✅ 포지션 정리 완료: OrderId=%v", closeOrder["orderId"])
	}
}

// TestRealTPSL 실제 TP/SL 주문 테스트
func TestRealTPSL(t *testing.T) {
	api := getTestAPI(t)
	setupTestEnvironment(t, api)
	
	quantity := minOrderQty
	
	t.Logf("\n🎯 TP/SL 주문 테스트")
	
	// 먼저 롱 포지션 진입
	t.Logf("\n1️⃣  롱 포지션 진입 (시장가 매수)...")
	entryOrder, err := api.MarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "LONG",
		Side:         "BUY",
		Quantity:     quantity,
	})
	if err != nil {
		t.Fatalf("❌ 진입 주문 실패: %v", err)
	}
	
	avgPrice := fmt.Sprintf("%v", entryOrder["avgPrice"])
	t.Logf("✅ 진입 완료: AvgPrice=%s", avgPrice)
	
	time.Sleep(1 * time.Second)
	
	// TP: 현재가보다 높은 가격 (+3%)
	var tpPrice float64
	fmt.Sscanf(avgPrice, "%f", &tpPrice)
	tpPrice = tpPrice * 1.03
	
	t.Logf("\n2️⃣  TP (Take Profit) 주문 설정 (+3%%)...")
	t.Logf("   진입가: %s", avgPrice)
	t.Logf("   익절가: %.4f", tpPrice)
	
	tpOrder, err := api.SetTPSL(TPSLParams{
		Symbol:        testSymbol,
		PositionSide:  "LONG",
		Side:          "SELL",
		Type:          "TAKE_PROFIT_MARKET",
		StopPrice:     tpPrice,
		ClosePosition: true,
		WorkingType:   "MARK_PRICE",
	})
	if err != nil {
		t.Fatalf("❌ TP 주문 실패: %v", err)
	}
	
	t.Logf("\n✅ TP 주문 설정 성공:")
	t.Logf("   OrderId: %v", tpOrder["orderId"])
	t.Logf("   Type: %v", tpOrder["type"])
	t.Logf("   StopPrice: %v", tpOrder["stopPrice"])
	t.Logf("   Status: %v", tpOrder["status"])
	
	// 검증
	if tpOrder["type"] != "TAKE_PROFIT_MARKET" && tpOrder["type"] != "TAKE_PROFIT" {
		t.Errorf("❌ 주문 타입 불일치: expected TAKE_PROFIT*, got %v", tpOrder["type"])
	}
	
	time.Sleep(1 * time.Second)
	
	// SL: 현재가보다 낮은 가격 (-3%)
	var slPrice float64
	fmt.Sscanf(avgPrice, "%f", &slPrice)
	slPrice = slPrice * 0.97
	
	t.Logf("\n3️⃣  SL (Stop Loss) 주문 설정 (-3%%)...")
	t.Logf("   진입가: %s", avgPrice)
	t.Logf("   손절가: %.4f", slPrice)
	
	slOrder, err := api.StopMarketOrder(OrderParams{
		Symbol:        testSymbol,
		PositionSide:  "LONG",
		Side:          "SELL",
		Type:          "STOP_MARKET",
		Quantity:      quantity,
		StopPrice:     slPrice,
		ClosePosition: true,
		WorkingType:   "MARK_PRICE",
	})
	if err != nil {
		t.Fatalf("❌ SL 주문 실패: %v", err)
	}
	
	t.Logf("\n✅ SL 주문 설정 성공:")
	t.Logf("   OrderId: %v", slOrder["orderId"])
	t.Logf("   Type: %v", slOrder["type"])
	t.Logf("   StopPrice: %v", slOrder["stopPrice"])
	t.Logf("   Status: %v", slOrder["status"])
	
	// 포지션 정리
	t.Logf("\n🧹 포지션 정리 (시장가 매도)...")
	time.Sleep(1 * time.Second)
	
	closeOrder, err := api.MarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "LONG",
		Side:         "SELL",
		Quantity:     quantity,
	})
	if err != nil {
		t.Logf("⚠️  포지션 정리 실패: %v", err)
	} else {
		t.Logf("✅ 포지션 정리 완료: OrderId=%v", closeOrder["orderId"])
	}
}

// TestRealCompleteScenario 전체 시나리오 테스트
func TestRealCompleteScenario(t *testing.T) {
	api := getTestAPI(t)
	setupTestEnvironment(t, api)
	
	quantity := minOrderQty
	
	t.Logf("\n🎬 전체 시나리오 테스트 시작")
	t.Logf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	// 1. 시장가 매수 (롱 진입)
	t.Logf("\n1️⃣  STEP 1: 시장가 매수 주문")
	buyOrder, err := api.MarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "LONG",
		Side:         "BUY",
		Quantity:     quantity,
	})
	if err != nil {
		t.Fatalf("❌ 매수 주문 실패: %v", err)
	}
	
	avgPrice := fmt.Sprintf("%v", buyOrder["avgPrice"])
	t.Logf("✅ 매수 완료: Price=%s, Qty=%.1f", avgPrice, quantity)
	
	time.Sleep(2 * time.Second)
	
	// 2. TP 설정
	var tpPrice float64
	fmt.Sscanf(avgPrice, "%f", &tpPrice)
	tpPrice = tpPrice * 1.05
	
	t.Logf("\n2️⃣  STEP 2: TP 설정 (+5%%)")
	tpOrder, err := api.SetTPSL(TPSLParams{
		Symbol:        testSymbol,
		PositionSide:  "LONG",
		Side:          "SELL",
		Type:          "TAKE_PROFIT_MARKET",
		StopPrice:     tpPrice,
		ClosePosition: true,
		WorkingType:   "MARK_PRICE",
	})
	if err != nil {
		t.Logf("⚠️  TP 설정 실패: %v", err)
	} else {
		t.Logf("✅ TP 설정 완료: Price=%.4f, OrderId=%v", tpPrice, tpOrder["orderId"])
	}
	
	time.Sleep(2 * time.Second)
	
	// 3. SL 설정
	var slPrice float64
	fmt.Sscanf(avgPrice, "%f", &slPrice)
	slPrice = slPrice * 0.95
	
	t.Logf("\n3️⃣  STEP 3: SL 설정 (-5%%)")
	slOrder, err := api.StopMarketOrder(OrderParams{
		Symbol:        testSymbol,
		PositionSide:  "LONG",
		Side:          "SELL",
		Type:          "STOP_MARKET",
		Quantity:      quantity,
		StopPrice:     slPrice,
		ClosePosition: true,
		WorkingType:   "MARK_PRICE",
	})
	if err != nil {
		t.Logf("⚠️  SL 설정 실패: %v", err)
	} else {
		t.Logf("✅ SL 설정 완료: Price=%.4f, OrderId=%v", slPrice, slOrder["orderId"])
	}
	
	time.Sleep(2 * time.Second)
	
	// 4. 포지션 정리
	t.Logf("\n4️⃣  STEP 4: 포지션 정리")
	closeOrder, err := api.MarketOrder(OrderParams{
		Symbol:       testSymbol,
		PositionSide: "LONG",
		Side:         "SELL",
		Quantity:     quantity,
	})
	if err != nil {
		t.Logf("⚠️  포지션 정리 실패: %v", err)
	} else {
		closePrice := fmt.Sprintf("%v", closeOrder["avgPrice"])
		t.Logf("✅ 포지션 정리 완료: Price=%s", closePrice)
	}
	
	t.Logf("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	t.Logf("🎉 전체 시나리오 테스트 완료!")
}
