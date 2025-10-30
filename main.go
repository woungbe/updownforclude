package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"woungbe.updateclaude/config"
	"woungbe.updateclaude/service"
)

func main() {
	fmt.Println("🚀 Starting Trading Bot...")
	fmt.Println()
	
	// 설정 로드
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	
	scanner := bufio.NewScanner(os.Stdin)
	
	// 강제 정리 옵션
	fmt.Println("⚠️  Do you want to FORCE CLEANUP all positions and orders first?")
	fmt.Println("  (This will close all open positions and cancel all orders)")
	fmt.Print("\nForce cleanup? (y/n, default: n): ")
	
	scanner.Scan()
	cleanupChoice := strings.ToLower(strings.TrimSpace(scanner.Text()))
	
	// 초기화시에 있으면 정리하는 구문인데.. 없어도 될듯? 
	if cleanupChoice == "y" || cleanupChoice == "yes" {
		fmt.Println("\n🚨 Starting Force Cleanup...")
		tempService := service.NewTradingService(cfg, "BUY")
		if err := tempService.ForceCleanupAll(); err != nil {
			log.Printf("⚠️  Force cleanup failed: %v", err)
		}
		fmt.Println("\n✅ Cleanup completed. Starting fresh...")
		fmt.Println()
	}
	
	// 초기 진입 방향 선택n
	fmt.Println("Select initial entry direction:")
	fmt.Println("  1. LONG (BUY)")
	fmt.Println("  2. SHORT (SELL)")
	fmt.Print("\nEnter choice (1 or 2): ")
	
	scanner.Scan()
	choice := strings.TrimSpace(scanner.Text())
	
	initialSide := "BUY"
	if choice == "2" {
		initialSide = "SELL"
	}
	
	fmt.Printf("\n✅ Selected: %s position\n\n", initialSide)
	
	// 트레이딩 서비스 생성
	tradingService := service.NewTradingService(cfg, initialSide)
	
	// 서비스 시작 (자동으로 첫 진입 실행됨)
	if err := tradingService.Start(); err != nil {
		log.Fatalf("Failed to start trading service: %v", err)
	}
	
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("✅ Trading bot is running...")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("\nThe bot will automatically:")
	fmt.Println("  • Monitor price changes")
	fmt.Println("  • Execute TP/SL orders")
	fmt.Println("  • Enter reverse positions when triggered")
	fmt.Println("  • Manage up to 5 position rounds")
	fmt.Println("\nPress Ctrl+C to stop the bot")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()
	
	// 종료 시그널 대기
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	
	fmt.Println("\n\n" + strings.Repeat("=", 60))
	fmt.Println("👋 Shutting down trading bot...")
	fmt.Println(strings.Repeat("=", 60))
	tradingService.Stop()
	fmt.Println("✅ Trading bot stopped successfully")
}
