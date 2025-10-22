//go:build real
// +build real

package binance

import (
	"fmt"
	"os"
	"testing"
	"time"
)

/*
실제 바이낸스 테스트넷 API를 사용하는 유저 데이터 테스트입니다.

실행 방법:
	go test -tags=real ./binance -v -run TestRealUserData

필수 환경변수:
	BINANCE_TESTNET_API_KEY=your-testnet-api-key
	BINANCE_TESTNET_API_SECRET=your-testnet-api-secret

주의사항:
	- 반드시 테스트넷에서만 실행하세요
	- 실제 자금이 사용되지 않습니다
*/

// getRealTestAPI 실제 테스트용 API 클라이언트
func getRealTestAPI(t *testing.T) *BinanceFuturesAPI {
	apiKey := os.Getenv("BINANCE_TESTNET_API_KEY")
	apiSecret := os.Getenv("BINANCE_TESTNET_API_SECRET")
	
	if apiKey == "" || apiSecret == "" {
		t.Skip("환경변수 미설정: BINANCE_TESTNET_API_KEY, BINANCE_TESTNET_API_SECRET")
	}
	
	return NewBinanceFuturesAPI(apiKey, apiSecret, true) // testnet = true
}

// TestRealGetListenKey 실제 Listen Key 생성 테스트
func TestRealGetListenKey(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("🔑 Listen Key 생성 테스트")
	
	listenKey, err := api.GetListenKey()
	if err != nil {
		t.Fatalf("❌ Listen Key 생성 실패: %v", err)
	}
	
	if listenKey == "" {
		t.Error("❌ Listen Key가 비어있음")
	}
	
	if len(listenKey) < 20 {
		t.Errorf("❌ Listen Key 길이가 너무 짧음: %d", len(listenKey))
	}
	
	t.Logf("✅ Listen Key 생성 성공: %s...", listenKey[:20])
	
	// Listen Key 정리
	time.Sleep(1 * time.Second)
	if err := api.CloseListenKey(); err != nil {
		t.Logf("⚠️  Listen Key 종료 실패: %v", err)
	}
}

// TestRealKeepAliveListenKey Listen Key 연장 테스트
func TestRealKeepAliveListenKey(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("🔄 Listen Key 연장 테스트")
	
	// Listen Key 생성
	listenKey, err := api.GetListenKey()
	if err != nil {
		t.Fatalf("❌ Listen Key 생성 실패: %v", err)
	}
	t.Logf("✅ Listen Key 생성: %s...", listenKey[:20])
	
	// 연장 테스트
	time.Sleep(2 * time.Second)
	err = api.KeepAliveListenKey()
	if err != nil {
		t.Fatalf("❌ Listen Key 연장 실패: %v", err)
	}
	t.Log("✅ Listen Key 연장 성공")
	
	// 정리
	api.CloseListenKey()
}

// TestRealGetBalance 실제 잔고 조회 테스트
func TestRealGetBalance(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("💰 잔고 조회 테스트")
	
	balances, err := api.GetBalance()
	if err != nil {
		t.Fatalf("❌ 잔고 조회 실패: %v", err)
	}
	
	if len(balances) == 0 {
		t.Error("❌ 잔고 목록이 비어있음")
	}
	
	t.Logf("✅ 잔고 조회 성공: %d개 자산", len(balances))
	
	// USDT 찾기
	found := false
	for _, balance := range balances {
		if balance.Asset == "USDT" {
			found = true
			t.Logf("   💵 USDT Balance: %.2f", balance.Balance)
			t.Logf("   💵 Available: %.2f", balance.AvailableBalance)
			t.Logf("   📊 Unrealized PnL: %.2f", balance.CrossUnPnl)
			break
		}
	}
	
	if !found {
		t.Error("❌ USDT 잔고를 찾을 수 없음")
	}
}

// TestRealGetUSDTBalance USDT 잔고 조회 테스트
func TestRealGetUSDTBalance(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("💵 USDT 잔고 조회 테스트")
	
	balance, err := api.GetUSDTBalance()
	if err != nil {
		t.Fatalf("❌ USDT 잔고 조회 실패: %v", err)
	}
	
	if balance.Asset != "USDT" {
		t.Errorf("❌ 자산이 USDT가 아님: %s", balance.Asset)
	}
	
	t.Logf("✅ USDT 잔고 조회 성공:")
	t.Logf("   Total: %.2f USDT", balance.Balance)
	t.Logf("   Available: %.2f USDT", balance.AvailableBalance)
	t.Logf("   Cross Wallet: %.2f USDT", balance.CrossWalletBalance)
	t.Logf("   Unrealized PnL: %.2f USDT", balance.CrossUnPnl)
}

// TestRealGetPositions 실제 포지션 조회 테스트
func TestRealGetPositions(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("📈 포지션 조회 테스트")
	
	positions, err := api.GetPositions()
	if err != nil {
		t.Fatalf("❌ 포지션 조회 실패: %v", err)
	}
	
	t.Logf("✅ 포지션 조회 성공: %d개 심볼", len(positions))
	
	// 열린 포지션 확인
	openPositions := 0
	for _, pos := range positions {
		if pos.PositionAmt != 0 {
			openPositions++
			side := "LONG"
			if pos.PositionAmt < 0 {
				side = "SHORT"
			}
			
			t.Logf("   📍 %s [%s] %dx", pos.Symbol, side, pos.Leverage)
			t.Logf("      Amount: %.8f", pos.PositionAmt)
			t.Logf("      Entry: %.4f | Mark: %.4f", pos.EntryPrice, pos.MarkPrice)
			t.Logf("      PnL: %.2f USDT", pos.UnRealizedProfit)
			t.Logf("      Margin Type: %s", pos.MarginType)
		}
	}
	
	if openPositions == 0 {
		t.Log("   ℹ️  열린 포지션 없음")
	} else {
		t.Logf("   ✅ 열린 포지션: %d개", openPositions)
	}
}

// TestRealGetPosition 특정 심볼 포지션 조회 테스트
func TestRealGetPosition(t *testing.T) {
	api := getRealTestAPI(t)
	symbol := "BTCUSDT"
	
	t.Logf("📊 %s 포지션 조회 테스트", symbol)
	
	position, err := api.GetPosition(symbol)
	if err != nil {
		// 포지션이 없을 수 있음
		if err.Error() == fmt.Sprintf("no open position found for symbol: %s", symbol) {
			t.Logf("ℹ️  %s 포지션 없음 (정상)", symbol)
			return
		}
		t.Fatalf("❌ 포지션 조회 실패: %v", err)
	}
	
	t.Logf("✅ %s 포지션 조회 성공:", symbol)
	t.Logf("   Position Amount: %.8f", position[0].PositionAmt)
	t.Logf("   Entry Price: %.2f", position[0].EntryPrice)
	t.Logf("   Mark Price: %.2f", position[0].MarkPrice)
	t.Logf("   Unrealized PnL: %.2f USDT", position[0].UnRealizedProfit)
	t.Logf("   Leverage: %dx", position[0].Leverage)
	t.Logf("   Position Side: %s", position[0].PositionSide)
}

// TestRealHasOpenPosition 포지션 존재 여부 확인 테스트
func TestRealHasOpenPosition(t *testing.T) {
	api := getRealTestAPI(t)
	symbol := "BTCUSDT"
	
	t.Logf("🔍 %s 포지션 존재 여부 확인", symbol)
	
	hasPosition, err := api.HasOpenPosition(symbol)
	if err != nil {
		t.Fatalf("❌ 확인 실패: %v", err)
	}
	
	if hasPosition {
		t.Logf("✅ %s 포지션 있음", symbol)
	} else {
		t.Logf("ℹ️  %s 포지션 없음", symbol)
	}
}

// TestRealGetPositionSummary 포지션 요약 정보 테스트
func TestRealGetPositionSummary(t *testing.T) {
	api := getRealTestAPI(t)
	symbol := "BTCUSDT"
	
	t.Logf("📋 %s 포지션 요약 조회", symbol)
	
	summary, err := api.GetPositionSummary(symbol)
	if err != nil {
		// 포지션이 없을 수 있음
		if err.Error() == fmt.Sprintf("no open position found for symbol: %s", symbol) {
			t.Logf("ℹ️  %s 포지션 없음 (정상)", symbol)
			return
		}
		t.Fatalf("❌ 요약 조회 실패: %v", err)
	}
	
	t.Log("✅ 포지션 요약:")
	t.Logf("   %s", summary)
}

// TestRealGetOpenOrders 미체결 주문 조회 테스트
func TestRealGetOpenOrders(t *testing.T) {
	api := getRealTestAPI(t)
	symbol := "BTCUSDT"
	
	t.Logf("📋 %s 미체결 주문 조회", symbol)
	
	orders, err := api.GetOpenOrders(symbol)
	if err != nil {
		t.Fatalf("❌ 미체결 주문 조회 실패: %v", err)
	}
	
	t.Logf("✅ 미체결 주문 조회 성공: %d개", len(orders))
	
	if len(orders) == 0 {
		t.Log("   ℹ️  미체결 주문 없음")
	} else {
		for i, order := range orders {
			t.Logf("   🎯 Order %d:", i+1)
			t.Logf("      ID: %d", order.OrderId)
			t.Logf("      Type: %s | Side: %s", order.Type, order.Side)
			t.Logf("      Position Side: %s", order.PositionSide)
			t.Logf("      Price: %.4f | Qty: %.8f", order.Price, order.OrigQty)
			if order.StopPrice > 0 {
				t.Logf("      Stop Price: %.4f", order.StopPrice)
			}
			t.Logf("      Status: %s", order.Status)
		}
	}
}

// TestRealGetAllOpenOrders 전체 미체결 주문 조회 테스트
func TestRealGetAllOpenOrders(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("📋 전체 미체결 주문 조회")
	
	orders, err := api.GetAllOpenOrders()
	if err != nil {
		t.Fatalf("❌ 전체 미체결 주문 조회 실패: %v", err)
	}
	
	t.Logf("✅ 전체 미체결 주문 조회 성공: %d개", len(orders))
	
	if len(orders) == 0 {
		t.Log("   ℹ️  미체결 주문 없음")
	} else {
		// 심볼별로 그룹화
		symbolOrders := make(map[string]int)
		for _, order := range orders {
			symbolOrders[order.Symbol]++
		}
		
		t.Log("   📊 심볼별 미체결 주문:")
		for symbol, count := range symbolOrders {
			t.Logf("      %s: %d개", symbol, count)
		}
	}
}

// TestRealGetSymbolLeverage 레버리지 조회 테스트
func TestRealGetSymbolLeverage(t *testing.T) {
	api := getRealTestAPI(t)
	symbol := "BTCUSDT"
	
	t.Logf("⚙️  %s 레버리지 조회", symbol)
	
	leverage, err := api.GetSymbolLeverage(symbol)
	if err != nil {
		t.Fatalf("❌ 레버리지 조회 실패: %v", err)
	}
	
	t.Logf("✅ 레버리지 조회 성공:")
	t.Logf("   Symbol: %s", leverage.Symbol)
	t.Logf("   Leverage: %dx", leverage.Leverage)
}

// TestRealGetAccountInfo 계정 정보 조회 테스트
func TestRealGetAccountInfo(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("👤 계정 정보 조회")
	
	account, err := api.GetAccountInfo()
	if err != nil {
		t.Fatalf("❌ 계정 정보 조회 실패: %v", err)
	}
	
	t.Log("✅ 계정 정보 조회 성공:")
	
	if totalWallet, ok := account["totalWalletBalance"]; ok {
		t.Logf("   Total Wallet Balance: %v USDT", totalWallet)
	}
	
	if totalUnPnl, ok := account["totalUnrealizedProfit"]; ok {
		t.Logf("   Total Unrealized PnL: %v USDT", totalUnPnl)
	}
	
	if totalMargin, ok := account["totalMarginBalance"]; ok {
		t.Logf("   Total Margin Balance: %v USDT", totalMargin)
	}
	
	if availableBalance, ok := account["availableBalance"]; ok {
		t.Logf("   Available Balance: %v USDT", availableBalance)
	}
}

// TestRealCompleteUserDataFlow 전체 유저 데이터 플로우 테스트
func TestRealCompleteUserDataFlow(t *testing.T) {
	api := getRealTestAPI(t)
	
	t.Log("🎬 전체 유저 데이터 플로우 테스트")
	t.Log("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	// 1. 잔고 조회
	t.Log("\n1️⃣  STEP 1: 잔고 조회")
	balance, err := api.GetUSDTBalance()
	if err != nil {
		t.Logf("⚠️  잔고 조회 실패: %v", err)
	} else {
		t.Logf("✅ USDT: %.2f (Available: %.2f)", 
			balance.Balance, balance.AvailableBalance)
	}
	
	time.Sleep(1 * time.Second)
	
	// 2. 포지션 조회
	t.Log("\n2️⃣  STEP 2: 포지션 조회")
	positions, err := api.GetPositions()
	if err != nil {
		t.Logf("⚠️  포지션 조회 실패: %v", err)
	} else {
		openCount := 0
		for _, pos := range positions {
			if pos.PositionAmt != 0 {
				openCount++
			}
		}
		t.Logf("✅ 전체: %d개, 열린 포지션: %d개", len(positions), openCount)
	}
	
	time.Sleep(1 * time.Second)
	
	// 3. 미체결 주문 조회
	t.Log("\n3️⃣  STEP 3: 미체결 주문 조회")
	orders, err := api.GetAllOpenOrders()
	if err != nil {
		t.Logf("⚠️  미체결 주문 조회 실패: %v", err)
	} else {
		t.Logf("✅ 미체결 주문: %d개", len(orders))
	}
	
	time.Sleep(1 * time.Second)
	
	// 4. 레버리지 조회
	t.Log("\n4️⃣  STEP 4: 레버리지 조회")
	leverage, err := api.GetSymbolLeverage("BTCUSDT")
	if err != nil {
		t.Logf("⚠️  레버리지 조회 실패: %v", err)
	} else {
		t.Logf("✅ BTCUSDT: %dx", leverage.Leverage)
	}
	
	time.Sleep(1 * time.Second)
	
	// 5. Listen Key 생성
	t.Log("\n5️⃣  STEP 5: Listen Key 생성")
	listenKey, err := api.GetListenKey()
	if err != nil {
		t.Logf("⚠️  Listen Key 생성 실패: %v", err)
	} else {
		t.Logf("✅ Listen Key: %s...", listenKey[:20])
		
		// Listen Key 정리
		time.Sleep(1 * time.Second)
		api.CloseListenKey()
	}
	
	t.Log("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	t.Log("🎉 전체 유저 데이터 플로우 테스트 완료!")
}
