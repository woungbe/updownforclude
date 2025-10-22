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

	"woungbe.updateclaude/config"
	"woungbe.updateclaude/websocket"
)

func main() {
	// 설정 로드
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("Starting WebSocket Example...\n")
	fmt.Printf("Symbol: %s (Testnet: %v)\n\n", cfg.DefaultSymbol, cfg.BinanceTestnet)

	// WebSocket 클라이언트 생성
	ws := websocket.NewBinanceWebSocket(cfg.BinanceTestnet)

	// 통계를 위한 변수
	priceCount := 0
	tradeCount := 0
	lastPrintTime := time.Now()

	// 가격 데이터 핸들러 등록
	ws.OnPrice(func(data websocket.PriceData) {
		priceCount++
		// 1초마다 한 번씩만 출력
		if time.Since(lastPrintTime) >= time.Second {
			fmt.Printf("💰 [PRICE] %s: %s\n",
				data.Symbol,
				data.Price)
			lastPrintTime = time.Now()
		}
	})

	// 체결 데이터 핸들러 등록
	ws.OnTrade(func(data websocket.TradeData) {
		tradeCount++
		side := "🟢 BUY "
		if data.IsBuyerMaker {
			side = "🔴 SELL"
		}
		fmt.Printf("📊 [TRADE] %s %s: %s @ %s\n",
			side,
			data.Symbol,
			data.Quantity,
			data.Price)
	})

	// 구독 시작 (가격 데이터와 체결 데이터 모두 구독)
	symbols := []string{cfg.DefaultSymbol}
	if err := ws.Subscribe(symbols, true, true); err != nil {
		log.Fatalf("Failed to subscribe: %v", err)
	}

	fmt.Println("✅ WebSocket connected successfully!")
	fmt.Println("📡 Receiving live data... Press Ctrl+C to exit.\n")

	// 통계 출력 고루틴
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			fmt.Printf("\n📈 Stats - Prices received: %d, Trades received: %d\n\n",
				priceCount, tradeCount)
		}
	}()

	// 종료 시그널 대기
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n\n👋 Shutting down...")
	fmt.Printf("Final Stats - Prices: %d, Trades: %d\n", priceCount, tradeCount)
	ws.Close()
}
*/