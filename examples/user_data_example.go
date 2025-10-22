package examples

/*
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"woungbe.updateclaude/binance"
	"woungbe.updateclaude/config"
	"woungbe.updateclaude/websocket"
)

func main() {
	fmt.Println("🚀 User Data Example")
	fmt.Println()

	// 설정 로드
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// API 클라이언트 생성
	api := binance.NewBinanceFuturesAPI(
		cfg.BinanceAPIKey,
		cfg.BinanceAPISecret,
		cfg.BinanceTestnet,
	)

	// ===== 1. 잔고 조회 =====
	fmt.Println("📊 1. 잔고 조회")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	usdtBalance, err := api.GetUSDTBalance()
	if err != nil {
		log.Printf("⚠️  USDT 잔고 조회 실패: %v", err)
	} else {
		fmt.Printf("💰 USDT 잔고:\n")
		fmt.Printf("   Total: %.2f USDT\n", usdtBalance.Balance)
		fmt.Printf("   Available: %.2f USDT\n", usdtBalance.AvailableBalance)
		fmt.Printf("   Unrealized PnL: %.2f USDT\n\n", usdtBalance.CrossUnPnl)
	}

	// ===== 2. 포지션 조회 =====
	fmt.Println("📈 2. 포지션 조회")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	positions, err := api.GetPositions()
	if err != nil {
		log.Printf("⚠️  포지션 조회 실패: %v", err)
	} else {
		hasPosition := false
		for _, pos := range positions {
			if pos.PositionAmt != 0 {
				hasPosition = true
				side := "LONG"
				if pos.PositionAmt < 0 {
					side = "SHORT"
				}

				pnlPct := 0.0
				if pos.EntryPrice != 0 && pos.PositionAmt != 0 {
					pnlPct = (pos.UnRealizedProfit / (pos.EntryPrice * pos.PositionAmt)) * 100
				}

				fmt.Printf("📍 %s [%s] %dx\n", pos.Symbol, side, pos.Leverage)
				fmt.Printf("   Amount: %.8f\n", pos.PositionAmt)
				fmt.Printf("   Entry: %.4f | Mark: %.4f\n", pos.EntryPrice, pos.MarkPrice)
				fmt.Printf("   PnL: %.2f USDT (%.2f%%)\n", pos.UnRealizedProfit, pnlPct)
				fmt.Printf("   Margin Type: %s\n\n", pos.MarginType)
			}
		}

		if !hasPosition {
			fmt.Println("   ℹ️  열린 포지션 없음\n")
		}
	}

	// ===== 3. 미체결 주문 조회 =====
	fmt.Println("📋 3. 미체결 주문 조회")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	openOrders, err := api.GetAllOpenOrders()
	if err != nil {
		log.Printf("⚠️  미체결 주문 조회 실패: %v", err)
	} else {
		if len(openOrders) == 0 {
			fmt.Println("   ℹ️  미체결 주문 없음\n")
		} else {
			for _, order := range openOrders {
				fmt.Printf("🎯 Order #%d [%s]\n", order.OrderId, order.Symbol)
				fmt.Printf("   Type: %s | Side: %s | Position: %s\n",
					order.Type, order.Side, order.PositionSide)
				fmt.Printf("   Price: %.4f | Qty: %.8f\n", order.Price, order.OrigQty)
				if order.StopPrice > 0 {
					fmt.Printf("   Stop Price: %.4f\n", order.StopPrice)
				}
				fmt.Printf("   Status: %s\n\n", order.Status)
			}
		}
	}

	// ===== 4. 심볼별 레버리지 조회 =====
	fmt.Println("⚙️  4. 레버리지 조회")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	leverage, err := api.GetSymbolLeverage(cfg.Strategy.Symbol)
	if err != nil {
		log.Printf("⚠️  레버리지 조회 실패: %v", err)
	} else {
		fmt.Printf("   %s: %dx\n\n", leverage.Symbol, leverage.Leverage)
	}

	// ===== 5. User Data Stream 시작 =====
	fmt.Println("🔔 5. User Data Stream 시작")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	listenKey, err := api.GetListenKey()
	if err != nil {
		log.Fatalf("Listen key 생성 실패: %v", err)
	}
	fmt.Printf("✅ Listen Key: %s...\n\n", listenKey[:20])

	// User Data WebSocket 생성
	userDataWS := websocket.NewUserDataWebSocket(cfg.BinanceTestnet, listenKey)

	// 계정 업데이트 핸들러
	userDataWS.OnAccountUpdate(func(update websocket.AccountUpdate) {
		fmt.Println("\n🔄 계정 업데이트 감지")

		// 잔고 업데이트
		for _, balance := range update.Balances {
			if balance.Asset == "USDT" {
				fmt.Printf("   💰 USDT: %s (변경: %s)\n",
					balance.WalletBalance, balance.BalanceChange)
			}
		}

		// 포지션 업데이트
		for _, pos := range update.Positions {
			if pos.PositionAmt != "0" {
				fmt.Printf("   📍 %s: %s @ %s (PnL: %s)\n",
					pos.Symbol, pos.PositionAmt, pos.EntryPrice, pos.UnrealizedPnL)
			}
		}
	})

	// 주문 업데이트 핸들러
	userDataWS.OnOrderUpdate(func(update websocket.OrderUpdate) {
		fmt.Println("\n🎯 주문 업데이트 감지")
		fmt.Printf("   Symbol: %s\n", update.Symbol)
		fmt.Printf("   Order ID: %d\n", update.OrderId)
		fmt.Printf("   Side: %s | Type: %s\n", update.Side, update.OrderType)
		fmt.Printf("   Status: %s → %s\n", update.OrderStatus, update.ExecutionType)
		fmt.Printf("   Price: %s | Qty: %s\n", update.Price, update.OrigQty)

		if update.OrderStatus == "FILLED" {
			fmt.Printf("   ✅ 체결 완료! Avg Price: %s\n", update.AvgPrice)
			if update.RealizedProfit != "0" {
				fmt.Printf("   💵 Realized PnL: %s USDT\n", update.RealizedProfit)
			}
		} else if update.OrderStatus == "CANCELED" {
			fmt.Println("   ❌ 주문 취소됨")
		}
	})

	// WebSocket 연결
	if err := userDataWS.Connect(); err != nil {
		log.Fatalf("User Data Stream 연결 실패: %v", err)
	}

	// Listen Key 연장 타이머 (30분마다)
	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			if err := api.KeepAliveListenKey(); err != nil {
				log.Printf("⚠️  Listen key 연장 실패: %v", err)
			} else {
				log.Println("✅ Listen key 연장 완료")
			}
		}
	}()

	fmt.Println("✅ User Data Stream 연결 완료")
	fmt.Println("\n실시간 계정 업데이트를 수신 중...")
	fmt.Println("Press Ctrl+C to exit\n")

	// 종료 시그널 대기
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n\n👋 Shutting down...")

	// 정리
	userDataWS.Close()
	if err := api.CloseListenKey(); err != nil {
		log.Printf("⚠️  Listen key 종료 실패: %v", err)
	}

	fmt.Println("✅ Shutdown complete")
}
*/