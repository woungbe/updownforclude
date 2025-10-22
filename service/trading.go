package service

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"sync"
	"time"

	"woungbe.updateclaude/binance"
	"woungbe.updateclaude/config"
	"woungbe.updateclaude/websocket"
)

// Position 포지션 정보
type Position struct {
	Symbol         string
	Side           string    // "BUY" or "SELL"
	Entries        []Entry   // 진입 기록
	Count          int       // 현재 진입 횟수 (1~5)
	TotalQuantity  float64   // 총 수량
	TotalInvestment float64  // 총 투입 마진 (실제 금액 / 레버리지)
	AvgPrice       float64   // 평균 진입가
	
	TPOrderID      string    // Take Profit 주문 ID
	SLOrderID      string    // Stop Loss 주문 ID
	NextEntryOrderID string  // 다음 회차 진입 주문 ID
}

// Entry 개별 진입 정보
type Entry struct {
	Price      float64
	Quantity   float64
	MarginUsed float64 // 사용된 마진
	Side       string
	Time       time.Time
}

// TradingService 트레이딩 서비스
type TradingService struct {
	config      *config.Config
	api         *binance.BinanceFuturesAPI
	ws          *websocket.BinanceWebSocket
	
	mu          sync.RWMutex
	position    *Position
	currentPrice float64
	marketInfo  *binance.MarketInfo
	
	running     bool
	stopChan    chan struct{}
	
	// 회차별 마진 금액 (실제 주문 금액 = 마진 * 레버리지)
	entryMargins []float64
	
	initialSide string // 초기 진입 방향
}

// NewTradingService 새로운 트레이딩 서비스 생성
func NewTradingService(cfg *config.Config, initialSide string) *TradingService {
	api := binance.NewBinanceFuturesAPI(
		cfg.BinanceAPIKey,
		cfg.BinanceAPISecret,
		cfg.BinanceTestnet,
	)
	
	ws := websocket.NewBinanceWebSocket(cfg.BinanceTestnet)
	
	if initialSide != "BUY" && initialSide != "SELL" {
		initialSide = "BUY" // 기본값
	}
	
	ts := &TradingService{
		config:      cfg,
		api:         api,
		ws:          ws,
		stopChan:    make(chan struct{}),
		initialSide: initialSide,
	}
	
	// 회차별 마진 금액 계산
	ts.calculateEntryMargins()
	
	return ts
}

// calculateEntryMargins 회차별 마진 금액 계산
func (ts *TradingService) calculateEntryMargins() {
	cfg := ts.config.Strategy
	maxPositions := cfg.MaxPositions
	multiplier := cfg.EntryMultiplier
	totalMargin := cfg.InvestmentAmount // 총 마진 금액
	
	// 등비수열의 합: S = a * (r^n - 1) / (r - 1)
	sumRatio := (math.Pow(multiplier, float64(maxPositions)) - 1) / (multiplier - 1)
	firstMargin := totalMargin / sumRatio
	
	ts.entryMargins = make([]float64, maxPositions)
	for i := 0; i < maxPositions; i++ {
		ts.entryMargins[i] = firstMargin * math.Pow(multiplier, float64(i))
	}
	
	log.Println("💰 Entry margins calculated (Margin amount, Order = Margin × Leverage):")
	for i, margin := range ts.entryMargins {
		orderAmount := margin * float64(cfg.Leverage)
		log.Printf("   Round %d: Margin=%.2f USDT, Order=%.2f USDT (×%d)",
			i+1, margin, orderAmount, cfg.Leverage)
	}
	log.Printf("   Total Margin: %.2f USDT", totalMargin)
}

// Start 서비스 시작
func (ts *TradingService) Start() error {
	ts.mu.Lock()
	if ts.running {
		ts.mu.Unlock()
		return fmt.Errorf("service already running")
	}
	ts.running = true
	ts.mu.Unlock()
	
	// 설정 출력
	ts.config.PrintStrategy()
	
	// 레버리지 설정
	if err := ts.api.SetLeverage(ts.config.Strategy.Symbol, ts.config.Strategy.Leverage); err != nil {
		log.Printf("⚠️  Failed to set leverage: %v", err)
	} else {
		log.Printf("✅ Leverage set to %dx", ts.config.Strategy.Leverage)
	}
	
	// 마켓 정보 조회
	marketInfo, err := ts.api.GetMarketInfo(ts.config.Strategy.Symbol)
	if err != nil {
		return fmt.Errorf("failed to get market info: %w", err)
	}
	ts.marketInfo = marketInfo
	log.Printf("✅ Market Info: MinQty=%.8f, StepSize=%.8f", marketInfo.MinQty, marketInfo.StepSize)
	
	// WebSocket 핸들러 등록
	ts.ws.OnPrice(ts.handlePriceUpdate)
	
	// WebSocket 구독 시작
	symbols := []string{ts.config.Strategy.Symbol}
	if err := ts.ws.Subscribe(symbols, true, false); err != nil {
		return fmt.Errorf("failed to subscribe websocket: %w", err)
	}
	
	log.Println("✅ Trading service started successfully")
	
	// 가격 수신 대기
	log.Println("⏳ Waiting for price data...")
	time.Sleep(3 * time.Second)
	
	// 초기 진입 (프로그램 시작과 동시에)
	log.Printf("🎯 Auto-entering initial position: %s", ts.initialSide)
	if err := ts.initialEntry(); err != nil {
		return fmt.Errorf("failed to enter initial position: %w", err)
	}
	
	// 메인 루프 시작
	go ts.mainLoop()
	
	return nil
}

// Stop 서비스 중지
func (ts *TradingService) Stop() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	
	if !ts.running {
		return
	}
	
	ts.running = false
	close(ts.stopChan)
	ts.ws.Close()
	
	log.Println("Trading service stopped")
}

// handlePriceUpdate 가격 업데이트 처리
func (ts *TradingService) handlePriceUpdate(data websocket.PriceData) {
	price, err := strconv.ParseFloat(data.Price, 64)
	if err != nil {
		return
	}
	
	ts.mu.Lock()
	ts.currentPrice = price
	ts.mu.Unlock()
}

// mainLoop 메인 로직 루프
func (ts *TradingService) mainLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ts.stopChan:
			return
		case <-ticker.C:
			ts.checkPositionStatus()
		}
	}
}

// checkPositionStatus 포지션 상태 체크
func (ts *TradingService) checkPositionStatus() {
	ts.mu.RLock()
	currentPrice := ts.currentPrice
	position := ts.position
	ts.mu.RUnlock()
	
	if currentPrice == 0 || position == nil {
		return
	}
	
	// 포지션 상태 출력
	ts.printPositionStatus(currentPrice, position)
}

// initialEntry 초기 진입 (1회차) - 시작과 동시에 자동 실행
func (ts *TradingService) initialEntry() error {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	
	if ts.position != nil {
		return fmt.Errorf("position already exists")
	}
	
	currentPrice := ts.currentPrice
	if currentPrice == 0 {
		return fmt.Errorf("current price not available")
	}
	
	side := ts.initialSide
	
	// 1회차 마진 금액
	margin := ts.entryMargins[0]
	leverage := float64(ts.config.Strategy.Leverage)
	
	// 실제 주문 금액 = 마진 * 레버리지
	orderAmount := margin * leverage
	
	// 수량 계산: 주문금액 / 가격
	quantity := orderAmount / currentPrice
	quantity = ts.roundQuantity(quantity)
	
	log.Printf("🎯 Initial Entry (Round 1/%d)", ts.config.Strategy.MaxPositions)
	log.Printf("   Side: %s", side)
	log.Printf("   Current Price: %.2f USDT", currentPrice)
	log.Printf("   Margin: %.2f USDT", margin)
	log.Printf("   Order Amount: %.2f USDT (Margin × %d)", orderAmount, int(leverage))
	log.Printf("   Quantity: %.8f", quantity)
	
	// 시장가 주문
	order, err := ts.api.MarketOrder(binance.OrderParams{
		Symbol:       ts.config.Strategy.Symbol,
		PositionSide: "BOTH", // 단일 포지션 모드
		Side:         side,
		Quantity:     quantity,
	})
	if err != nil {
		return fmt.Errorf("market order failed: %w", err)
	}
	
	log.Printf("✅ Market order executed: %+v", order)
	
	// 포지션 생성
	position := &Position{
		Symbol:          ts.config.Strategy.Symbol,
		Side:            side,
		Count:           1,
		TotalQuantity:   quantity,
		TotalInvestment: margin,
		AvgPrice:        currentPrice,
		Entries: []Entry{
			{
				Price:      currentPrice,
				Quantity:   quantity,
				MarginUsed: margin,
				Side:       side,
				Time:       time.Now(),
			},
		},
	}
	
	ts.position = position
	
	// TP/SL 설정
	if err := ts.setTPSL(position); err != nil {
		log.Printf("⚠️  Failed to set TP/SL: %v", err)
	}
	
	// 2회차 진입 주문 설정 (반대 방향)
	if err := ts.setNextEntry(position); err != nil {
		log.Printf("⚠️  Failed to set next entry: %v", err)
	}
	
	log.Println("✅ Initial position established successfully")
	
	return nil
}

// setTPSL TP/SL 주문 설정
func (ts *TradingService) setTPSL(position *Position) error {
	cfg := ts.config.Strategy
	
	// TP 가격 계산
	tpPrice := position.AvgPrice * (1 + cfg.TakeProfitPct/100)
	tpSide := "SELL"
	if position.Side == "SELL" {
		tpPrice = position.AvgPrice * (1 - cfg.TakeProfitPct/100)
		tpSide = "BUY"
	}
	
	// SL 가격 계산
	slPrice := position.AvgPrice * (1 - cfg.StopLossPct/100)
	slSide := "SELL"
	if position.Side == "SELL" {
		slPrice = position.AvgPrice * (1 + cfg.StopLossPct/100)
		slSide = "BUY"
	}
	
	log.Printf("📊 Setting TP/SL")
	log.Printf("   TP: %.2f USDT (%s, +%.2f%%)", tpPrice, tpSide, cfg.TakeProfitPct)
	log.Printf("   SL: %.2f USDT (%s, -%.2f%%)", slPrice, slSide, cfg.StopLossPct)
	
	// Take Profit 주문
	tpOrder, err := ts.api.SetTPSL(binance.TPSLParams{
		Symbol:       position.Symbol,
		PositionSide: "BOTH",
		Side:         tpSide,
		StopPrice:    tpPrice,
		Quantity:     position.TotalQuantity,
	})
	if err != nil {
		return fmt.Errorf("TP order failed: %w", err)
	}
	log.Printf("✅ TP order set: %+v", tpOrder)
	
	// Stop Loss 주문
	slOrder, err := ts.api.StopMarketOrder(binance.OrderParams{
		Symbol:       position.Symbol,
		PositionSide: "BOTH",
		Side:         slSide,
		StopPrice:    slPrice,
		Quantity:     position.TotalQuantity,
		ReduceOnly:   true,
	})
	if err != nil {
		return fmt.Errorf("SL order failed: %w", err)
	}
	log.Printf("✅ SL order set: %+v", slOrder)
	
	return nil
}

// setNextEntry 다음 회차 진입 주문 설정 (반대 방향)
func (ts *TradingService) setNextEntry(position *Position) error {
	if position.Count >= ts.config.Strategy.MaxPositions {
		log.Println("⚠️  Max positions reached, no next entry")
		return nil
	}
	
	cfg := ts.config.Strategy
	nextCount := position.Count + 1
	
	// 반대 포지션 방향
	nextSide := "SELL"
	if position.Side == "SELL" {
		nextSide = "BUY"
	}
	
	// 진입 가격 계산 (반대 매매 간격)
	entryPrice := position.AvgPrice * (1 - cfg.ReverseEntryPct/100)
	if position.Side == "SELL" {
		entryPrice = position.AvgPrice * (1 + cfg.ReverseEntryPct/100)
	}
	
	// 다음 회차 마진 금액
	nextMargin := ts.entryMargins[nextCount-1]
	leverage := float64(cfg.Leverage)
	
	// 실제 주문 금액 = 마진 * 레버리지
	nextOrderAmount := nextMargin * leverage
	
	// 수량 계산
	nextQuantity := nextOrderAmount / entryPrice
	nextQuantity = ts.roundQuantity(nextQuantity)
	
	log.Printf("📌 Setting next entry order (Round %d/%d)",
		nextCount, cfg.MaxPositions)
	log.Printf("   Side: %s (Reverse direction)", nextSide)
	log.Printf("   Entry Price: %.2f USDT (-%.2f%%)", entryPrice, cfg.ReverseEntryPct)
	log.Printf("   Margin: %.2f USDT", nextMargin)
	log.Printf("   Order Amount: %.2f USDT (Margin × %d)", nextOrderAmount, int(leverage))
	log.Printf("   Quantity: %.8f", nextQuantity)
	
	// Stop Market 주문
	order, err := ts.api.StopMarketOrder(binance.OrderParams{
		Symbol:       position.Symbol,
		PositionSide: "BOTH",
		Side:         nextSide,
		StopPrice:    entryPrice,
		Quantity:     nextQuantity,
	})
	if err != nil {
		return fmt.Errorf("next entry order failed: %w", err)
	}
	
	log.Printf("✅ Next entry Stop Market order set: %+v", order)
	
	return nil
}

// roundQuantity 수량을 마켓의 stepSize에 맞게 반올림
func (ts *TradingService) roundQuantity(quantity float64) float64 {
	if ts.marketInfo == nil {
		return quantity
	}
	
	stepSize := ts.marketInfo.StepSize
	if stepSize == 0 {
		return quantity
	}
	
	precision := int(math.Round(math.Log10(1 / stepSize)))
	multiplier := math.Pow(10, float64(precision))
	
	return math.Floor(quantity*multiplier) / multiplier
}

// printPositionStatus 포지션 상태 출력
func (ts *TradingService) printPositionStatus(currentPrice float64, position *Position) {
	cfg := ts.config.Strategy
	leverage := float64(cfg.Leverage)
	
	// 손익 계산 (마진 기준)
	pnl := 0.0
	pnlPct := 0.0
	
	if position.Side == "BUY" {
		pnl = ((currentPrice - position.AvgPrice) / position.AvgPrice) * position.TotalInvestment * leverage
		pnlPct = ((currentPrice - position.AvgPrice) / position.AvgPrice) * 100 * leverage
	} else {
		pnl = ((position.AvgPrice - currentPrice) / position.AvgPrice) * position.TotalInvestment * leverage
		pnlPct = ((position.AvgPrice - currentPrice) / position.AvgPrice) * 100 * leverage
	}
	
	// TP/SL 가격 계산
	tpPrice := position.AvgPrice * (1 + cfg.TakeProfitPct/100)
	slPrice := position.AvgPrice * (1 - cfg.StopLossPct/100)
	if position.Side == "SELL" {
		tpPrice = position.AvgPrice * (1 - cfg.TakeProfitPct/100)
		slPrice = position.AvgPrice * (1 + cfg.StopLossPct/100)
	}
	
	log.Printf("📊 Position Status [Round %d/%d]",
		position.Count, cfg.MaxPositions)
	log.Printf("   Side: %s", position.Side)
	log.Printf("   Quantity: %.8f", position.TotalQuantity)
	log.Printf("   Avg Entry: %.2f USDT", position.AvgPrice)
	log.Printf("   Current Price: %.2f USDT", currentPrice)
	log.Printf("   Total Margin: %.2f USDT", position.TotalInvestment)
	log.Printf("   PnL: %.2f USDT (%.2f%%)", pnl, pnlPct)
	log.Printf("   TP Target: %.2f USDT", tpPrice)
	log.Printf("   SL Target: %.2f USDT", slPrice)
	log.Println()
}

// GetPosition 현재 포지션 반환
func (ts *TradingService) GetPosition() *Position {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.position
}

// GetCurrentPrice 현재 가격 반환
func (ts *TradingService) GetCurrentPrice() float64 {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.currentPrice
}
