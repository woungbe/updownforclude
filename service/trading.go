package service

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"woungbe.updateclaude/binance"
	"woungbe.updateclaude/config"
	"woungbe.updateclaude/websocket"
)

// Position 포지션 정보
type Position struct {
	Symbol           string
	Side             string    // "BUY" or "SELL"
	PositionSide     string    // "LONG" or "SHORT" (Hedge Mode)
	Entries          []Entry   // 진입 기록
	Count            int       // 현재 진입 횟수 (1~5)
	TotalQuantity    float64   // 총 수량
	TotalInvestment  float64   // 총 투입 마진 (실제 금액 / 레버리지)
	AvgPrice         float64   // 평균 진입가
	TPOrderID        string    // Take Profit 주문 ID
	SLOrderID        string    // Stop Loss 주문 ID
	NextEntryOrderID string    // 다음 회차 진입 주문 ID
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
	config       *config.Config
	api          *binance.BinanceFuturesAPI
	ws           *websocket.BinanceWebSocket

	mu           sync.RWMutex
	position     *Position
	currentPrice float64
	marketInfo   *binance.MarketInfo

	running    bool
	restarting bool // ✅ 재시작 진행 중 가드
	stopChan   chan struct{}

	// 회차별 마진 금액 (실제 주문 금액 = 마진 * 레버리지)
	entryMargins []float64

	initialSide  string // 초기 진입 방향 (BUY 또는 SELL)
	positionSide string // 포지션 방향 (LONG 또는 SHORT) - Hedge Mode 전용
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

	// Hedge Mode: BUY -> LONG, SELL -> SHORT
	positionSide := "LONG"
	if initialSide == "SELL" {
		positionSide = "SHORT"
	}

	ts := &TradingService{
		config:       cfg,
		api:          api,
		ws:           ws,
		stopChan:     make(chan struct{}),
		initialSide:  initialSide,
		positionSide: positionSide,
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
	log.Printf("🔄 Position Mode: HEDGE (positionSide: %s)", ts.positionSide)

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

	// 가격 WebSocket 핸들러 등록
	ts.ws.OnPrice(ts.handlePriceUpdate)

	// 유저 데이터 스트림 시작 (listenKey 발급)
	listenKey, err := ts.api.GetListenKey()
	if err != nil {
		return fmt.Errorf("failed to start user data stream: %w", err)
	}
	log.Printf("✅ User Data Stream started (listenKey=%s)", listenKey)

	// 주문 업데이트 핸들러 등록 (USER_DATA 스트림)
	ts.ws.OnOrderUpdate(ts.handleOrderUpdate)
	// USER_DATA 구독 (주문/체결 이벤트 수신)
	if err := ts.ws.SubscribeUserData(listenKey); err != nil {
		return fmt.Errorf("failed to subscribe user data stream: %w", err)
	}

	// 가격 스트림 구독 시작
	symbols := []string{ts.config.Strategy.Symbol}
	if err := ts.ws.Subscribe(symbols, true, false); err != nil {
		return fmt.Errorf("failed to subscribe websocket: %w", err)
	}

	log.Println("✅ Trading service started successfully")

	// 가격 수신 대기
	log.Println("⏳ Waiting for price data...")
	time.Sleep(3 * time.Second)

	// 초기 진입 (프로그램 시작과 동시에)
	log.Printf("🎯 Auto-entering initial position: %s (Position: %s)", ts.initialSide, ts.positionSide)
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

// ForceCleanupAll 강제로 모든 포지션과 주문 정리 (프로그램 시작 시 또는 긴급 상황)
func (ts *TradingService) ForceCleanupAll() error {
	symbol := ts.config.Strategy.Symbol

	log.Println("")
	log.Println("=" + strings.Repeat("=", 60))
	log.Println("🚨 FORCE CLEANUP: Closing all positions and orders")
	log.Println("=" + strings.Repeat("=", 60))

	// 1단계: 모든 미체결 주문 취소
	log.Println("📋 [Step 1/3] Cancelling all open orders...")
	if err := ts.cancelAllOpenOrdersWithRetry(symbol); err != nil {
		log.Printf("⚠️  Warning: Failed to cancel orders: %v", err)
	} else {
		log.Println("✅ All orders cancelled")
	}

	time.Sleep(500 * time.Millisecond)

	// 2단계: 모든 포지션 조회 및 청산
	log.Println("📋 [Step 2/3] Checking and closing all positions...")
	positions, err := ts.api.GetPosition(symbol)
	if err != nil {
		return fmt.Errorf("failed to get positions: %w", err)
	}

	hasPositions := false
	for _, pos := range positions {
		if math.Abs(pos.PositionAmt) > 0 {
			hasPositions = true
			log.Printf("🔍 Found open position: %s (PositionSide=%s, Amt=%.8f)",
				pos.Symbol, pos.PositionSide, pos.PositionAmt)

			// 청산을 위한 Side 결정
			side := "SELL"
			if pos.PositionSide == "SHORT" {
				side = "BUY"
			}

			qty := math.Abs(pos.PositionAmt)
			log.Printf("🔻 Closing position: %s %s %.8f (reduceOnly)",
				pos.PositionSide, side, qty)

			_, err := ts.api.MarketOrder(binance.OrderParams{
				Symbol:       symbol,
				PositionSide: pos.PositionSide,
				Side:         side,
				Quantity:     qty,
				ReduceOnly:   true,
			})
			if err != nil {
				log.Printf("❌ Failed to close %s position: %v", pos.PositionSide, err)
			} else {
				log.Printf("✅ %s position closed", pos.PositionSide)
			}
			time.Sleep(300 * time.Millisecond)
		}
	}

	if !hasPositions {
		log.Println("ℹ️  No open positions found")
	}

	// 3단계: 최종 검증
	time.Sleep(1 * time.Second)
	log.Println("📋 [Step 3/3] Final verification...")

	// 포지션 재확인
	positions, err = ts.api.GetPosition(symbol)
	if err != nil {
		return fmt.Errorf("failed to verify positions: %w", err)
	}

	remainingPositions := 0
	for _, pos := range positions {
		if math.Abs(pos.PositionAmt) > 0 {
			remainingPositions++
			log.Printf("⚠️  Position still exists: %s (%.8f)",
				pos.PositionSide, pos.PositionAmt)
		}
	}

	// 주문 재확인
	openOrders, err := ts.api.GetOpenOrders(symbol)
	if err != nil {
		return fmt.Errorf("failed to verify orders: %w", err)
	}

	if len(openOrders) > 0 {
		log.Printf("⚠️  %d orders still open:", len(openOrders))
		for _, order := range openOrders {
			log.Printf("   - OrderID: %d, Type: %s, Side: %s, PositionSide: %s",
				order.OrderID, order.Type, order.Side, order.PositionSide)
		}
	}

	// 로컬 상태 초기화
	ts.mu.Lock()
	ts.position = nil
	ts.mu.Unlock()

	log.Println("")
	if remainingPositions == 0 && len(openOrders) == 0 {
		log.Println("✅ CLEANUP COMPLETE: All positions and orders cleared")
	} else {
		log.Printf("⚠️  CLEANUP FINISHED: %d positions, %d orders remaining",
			remainingPositions, len(openOrders))
	}
	log.Println("="+ strings.Repeat("=", 60))
	log.Println("")

	return nil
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
	positionSide := ts.positionSide

	// 1회차 마진 금액
	margin := ts.entryMargins[0]
	leverage := float64(ts.config.Strategy.Leverage)

	// 실제 주문 금액 = 마진 * 레버리지
	orderAmount := margin * leverage

	// 수량 계산: 주문금액 / 가격
	quantity := orderAmount / currentPrice
	quantity = ts.roundQuantity(quantity)

	log.Printf("🎯 Initial Entry (Round 1/%d)", ts.config.Strategy.MaxPositions)
	log.Printf("   Position Side: %s (Hedge Mode)", positionSide)
	log.Printf("   Side: %s", side)
	log.Printf("   Current Price: %.2f USDT", currentPrice)
	log.Printf("   Margin: %.2f USDT", margin)
	log.Printf("   Order Amount: %.2f USDT (Margin × %d)", orderAmount, int(leverage))
	log.Printf("   Quantity: %.8f", quantity)

	// 시장가 주문 (Hedge Mode)
	order, err := ts.api.MarketOrder(binance.OrderParams{
		Symbol:       ts.config.Strategy.Symbol,
		PositionSide: positionSide, // LONG 또는 SHORT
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
		PositionSide:    positionSide,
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

	// 포지션 진입 직후 즉시 TP/SL 설정 (현재 포지션)
	log.Println("⏳ Setting TP/SL orders for current position...")
	time.Sleep(1 * time.Second) // 포지션 반영 대기

	if err := ts.ensureTPSL(position); err != nil {
		log.Printf("❌ Failed to set TP/SL for current position: %v", err)
		return fmt.Errorf("TP/SL setup failed: %w", err)
	}

	// 포지션 진입 직후 즉시 2회차 조건부 주문 설정 (반대 방향)
	log.Println("⏳ Setting conditional order for next entry...")
	time.Sleep(500 * time.Millisecond)

	if err := ts.setNextEntry(position); err != nil {
		log.Printf("❌ Failed to set next entry: %v", err)
		return fmt.Errorf("Next entry setup failed: %w", err)
	}

	log.Println("✅ Initial position established successfully with TP/SL and conditional orders")

	return nil
}

// setTPSL TP/SL 주문 설정 (Hedge Mode) - 현재 포지션 기준
func (ts *TradingService) setTPSL(position *Position) error {
	cfg := ts.config.Strategy

	// 현재 포지션의 평균 진입가 기준으로 TP/SL 계산
	entryPrice := position.AvgPrice

	// TP 가격 및 Side 계산
	var tpPrice float64
	var tpSide string

	if position.PositionSide == "LONG" {
		// LONG 포지션: 진입가보다 높은 가격에서 매도
		tpPrice = entryPrice * (1 + cfg.TakeProfitPct/100)
		tpSide = "SELL" // LONG 포지션 청산
	} else { // SHORT
		// SHORT 포지션: 진입가보다 낮은 가격에서 매수
		tpPrice = entryPrice * (1 - cfg.TakeProfitPct/100)
		tpSide = "BUY" // SHORT 포지션 청산
	}

	// SL 가격 및 Side 계산
	var slPrice float64
	var slSide string

	if position.PositionSide == "LONG" {
		// LONG 포지션: 진입가보다 낮은 가격에서 매도
		slPrice = entryPrice * (1 - cfg.StopLossPct/100)
		slSide = "SELL" // LONG 포지션 청산
	} else { // SHORT
		// SHORT 포지션: 진입가보다 높은 가격에서 매수
		slPrice = entryPrice * (1 + cfg.StopLossPct/100)
		slSide = "BUY" // SHORT 포지션 청산
	}

	// 가격 반올림 (TickSize 기준)
	tpPrice = ts.roundPrice(tpPrice)
	slPrice = ts.roundPrice(slPrice)

	log.Printf("📊 Setting TP/SL Orders (Position: %s, Entry: %.2f)", position.PositionSide, entryPrice)
	log.Printf("   TP: %.2f USDT (Side: %s, +%.2f%% from entry)", tpPrice, tpSide, cfg.TakeProfitPct)
	log.Printf("   SL: %.2f USDT (Side: %s, -%.2f%% from entry)", slPrice, slSide, cfg.StopLossPct)
	log.Printf("   Quantity: %.8f", position.TotalQuantity)

	// Take Profit 주문 (TAKE_PROFIT_MARKET)
	log.Println("   🎯 Placing Take Profit order...")
	tpOrder, err := ts.api.SetTPSL(binance.TPSLParams{
		Symbol:        position.Symbol,
		PositionSide:  position.PositionSide, // LONG 또는 SHORT
		Side:          tpSide,
		StopPrice:     tpPrice,
		Type:          "TAKE_PROFIT_MARKET",
		ClosePosition: true,
		WorkingType:   "CONTRACT_PRICE",
	})
	if err != nil {
		log.Printf("   ❌ TP order failed: %v", err)
		return fmt.Errorf("TP order failed: %w", err)
	}
	log.Printf("   ✅ TP order placed successfully: %+v", tpOrder)

	// Stop Loss 주문 (STOP_MARKET with reduceOnly)
	log.Println("   🛡️  Placing Stop Loss order...")
	slOrder, err := ts.api.SetTPSL(binance.TPSLParams{
		Symbol:        position.Symbol,
		PositionSide:  position.PositionSide, // LONG 또는 SHORT
		Side:          slSide,
		StopPrice:     slPrice,
		Type:          "STOP_MARKET",
		ClosePosition: true,
		WorkingType:   "CONTRACT_PRICE",
	})
	if err != nil {
		log.Printf("   ❌ SL order failed: %v", err)
		return fmt.Errorf("SL order failed: %w", err)
	}
	log.Printf("   ✅ SL order placed successfully: %+v", slOrder)

	return nil
}

// setNextEntry 다음 회차 진입 조건부 주문 설정 (반대 방향, Hedge Mode)
func (ts *TradingService) setNextEntry(position *Position) error {
	log.Printf("📌 [DEBUG] setNextEntry called: Count=%d, MaxPositions=%d", 
		position.Count, ts.config.Strategy.MaxPositions)
	
	if position.Count >= ts.config.Strategy.MaxPositions {
		log.Printf("⚠️  Max positions reached (%d/%d), no next entry", 
			position.Count, ts.config.Strategy.MaxPositions)
		// 6회차 이후에 처리하는 방식 등록해야됨 !!
		return nil
	}

	// 이 포지션에 TP/SL 이 없다면 우선 세팅 (로컬 체크는 빠르게 패스하고, 실제 거래소는 verifyAndEnsureTPSL에서 확인)
	if err := ts.ensureTPSL(position); err != nil {
		log.Printf("❌ ensureTPSL failed: %v", err)
		// 정책상 여기서 return err 해도 됨. 현재는 경고만 남기고 계속.
	}

	cfg := ts.config.Strategy
	nextCount := position.Count + 1

	log.Printf("📌 [DEBUG] Next entry will be Round %d/%d", nextCount, cfg.MaxPositions)

	// 현재 포지션의 평균 진입가 기준
	currentEntryPrice := position.AvgPrice

	// 반대 포지션 방향 (Hedge Mode)
	nextPositionSide := OtherSide(position.PositionSide)
	var nextSide string
	var entryPrice float64

	if position.PositionSide == "LONG" {
		// LONG 포지션 -> 가격 하락시 SHORT 진입
		nextSide = "SELL" // SHORT 진입은 SELL
		entryPrice = currentEntryPrice * (1 - cfg.ReverseEntryPct/100)
	} else { // SHORT
		// SHORT 포지션 -> 가격 상승시 LONG 진입
		nextSide = "BUY" // LONG 진입은 BUY
		entryPrice = currentEntryPrice * (1 + cfg.ReverseEntryPct/100)
	}

	// 가격 반올림
	entryPrice = ts.roundPrice(entryPrice)

	// 다음 회차 마진 금액
	nextMargin := ts.entryMargins[nextCount-1]
	leverage := float64(cfg.Leverage)

	// 실제 주문 금액 = 마진 * 레버리지
	nextOrderAmount := nextMargin * leverage

	// 수량 계산
	nextQuantity := nextOrderAmount / entryPrice
	nextQuantity = ts.roundQuantity(nextQuantity)

	log.Printf("📌 Setting Conditional Order for Next Entry (Round %d/%d)", nextCount, cfg.MaxPositions)
	log.Printf("   Current Position: %s at %.2f USDT", position.PositionSide, currentEntryPrice)
	log.Printf("   Next Position: %s (Reverse direction)", nextPositionSide)
	log.Printf("   Entry Trigger: %.2f USDT (%.2f%% from current)", entryPrice, cfg.ReverseEntryPct)
	log.Printf("   Side: %s", nextSide)
	log.Printf("   Margin: %.2f USDT", nextMargin)
	log.Printf("   Order Amount: %.2f USDT (Margin × %d)", nextOrderAmount, int(leverage))
	log.Printf("   Quantity: %.8f", nextQuantity)

	// STOP_MARKET 조건부 주문 (반대 방향으로 새 포지션 진입)
	log.Println("   ⏰ Placing conditional STOP_MARKET order...")
	_, err := ts.api.StopMarketOrder(binance.OrderParams{
		Symbol:        position.Symbol,
		PositionSide:  nextPositionSide, // 반대 포지션
		Side:          nextSide,
		Type:          "STOP_MARKET",
		StopPrice:     entryPrice,
		Quantity:      nextQuantity,
		ClosePosition: false,
		WorkingType:   "CONTRACT_PRICE",
	})
	if err != nil {
		log.Printf("   ❌ Conditional order failed: %v", err)
		return fmt.Errorf("next entry order failed: %w", err)
	}

	log.Printf("   ✅ Conditional order placed successfully")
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

// roundPrice 가격을 마켓의 tickSize에 맞게 반올림
func (ts *TradingService) roundPrice(price float64) float64 {
	if ts.marketInfo == nil {
		return price
	}

	tickSize := ts.marketInfo.TickSize
	if tickSize == 0 {
		return price
	}

	precision := int(math.Round(math.Log10(1 / tickSize)))
	multiplier := math.Pow(10, float64(precision))

	return math.Round(price*multiplier) / multiplier
}

// printPositionStatus 포지션 상태 출력
func (ts *TradingService) printPositionStatus(currentPrice float64, position *Position) {
	cfg := ts.config.Strategy
	leverage := float64(cfg.Leverage)

	// 손익 계산 (마진 기준)
	pnl := 0.0
	pnlPct := 0.0

	if position.PositionSide == "LONG" {
		pnl = ((currentPrice - position.AvgPrice) / position.AvgPrice) * position.TotalInvestment * leverage
		pnlPct = ((currentPrice - position.AvgPrice) / position.AvgPrice) * 100 * leverage
	} else { // SHORT
		pnl = ((position.AvgPrice - currentPrice) / position.AvgPrice) * position.TotalInvestment * leverage
		pnlPct = ((position.AvgPrice - currentPrice) / position.AvgPrice) * 100 * leverage
	}

	// TP/SL 가격 계산
	tpPrice := position.AvgPrice * (1 + cfg.TakeProfitPct/100)
	slPrice := position.AvgPrice * (1 - cfg.StopLossPct/100)
	if position.PositionSide == "SHORT" {
		tpPrice = position.AvgPrice * (1 - cfg.TakeProfitPct/100)
		slPrice = position.AvgPrice * (1 + cfg.StopLossPct/100)
	}
	

	// log.Printf("📊 Position Status [Round %d/%d] - %s Position",
	// 	position.Count, cfg.MaxPositions, position.PositionSide)
	// log.Printf("   Side: %s", position.Side)
	// log.Printf("   Quantity: %.8f", position.TotalQuantity)
	// log.Printf("   Avg Entry: %.2f USDT", position.AvgPrice)
	// log.Printf("   Current Price: %.2f USDT", currentPrice)
	// log.Printf("   Total Margin: %.2f USDT", position.TotalInvestment)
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

// (가정) 바이낸스 선물 ORDER_TRADE_UPDATE를 래핑한 구조체
// 필드명이 다르면 아래 사용부의 이름만 맞춰주세요.
type OrderUpdate = websocket.WSOrderUpdate
// 예시 필드: Symbol, OrderType, Status, ClosePosition bool, Side, PositionSide, AvgPrice, ExecutedQty

// 주문 업데이트 콜백
func (ts *TradingService) handleOrderUpdate(u OrderUpdate) {
	// 관심 심볼만 처리
	if u.Symbol != ts.config.Strategy.Symbol {
		return
	}

	// 🔍 모든 주문 업데이트 로깅 (디버깅용)
	log.Printf("📨 Order Update Received:")
	log.Printf("   Symbol: %s", u.Symbol)
	log.Printf("   OrderID: %d", u.OrderID)
	log.Printf("   Type: %s", u.OrderType)
	log.Printf("   Status: %s", u.Status)
	log.Printf("   Side: %s", u.Side)
	log.Printf("   PositionSide: %s", u.PositionSide)
	log.Printf("   ClosePosition: %v", u.ClosePosition)
	log.Printf("   AvgPrice: %.2f", u.AvgPrice)
	log.Printf("   ExecutedQty: %.8f", u.ExecutedQty)
	log.Println()

	// ① 조건부 진입(STOP_MARKET 또는 MARKET) 주문 체결 → 반대 포지션 신규 진입
	// STOP_MARKET이 트리거되면 MARKET 주문으로 변환됨
	// 주의: initialEntry는 MARKET이지만 position이 nil이므로 여기서 걸리지 않음
	if u.OrderType == "MARKET" && u.Status == "FILLED" && !u.ClosePosition {
		// 포지션이 있는 경우에만 처리 (초기 진입은 제외)
		ts.mu.RLock()
		currentPosition := ts.position
		ts.mu.RUnlock()

		if currentPosition != nil {
			// 조건부 진입은 현재 포지션과 **반대 방향**이어야 함
			// 같은 방향이면 initialEntry의 체결 이벤트이므로 무시
			if u.PositionSide != currentPosition.PositionSide {
				// MARKET 또는 STOP_MARKET이고 ClosePosition=false면 조건부 진입
				if u.OrderType == "MARKET" || u.OrderType == "STOP_MARKET" {
					log.Printf("🎯 [ENTRY] Conditional entry triggered!")
					log.Printf("   Type: %s", u.OrderType)
					log.Printf("   Position: %s (%s)", u.PositionSide, u.Side)
					log.Printf("   Price: %.2f", u.AvgPrice)
					log.Printf("   Quantity: %.8f", u.ExecutedQty)
					log.Println()
					ts.onConditionalEntryFilled(u)
					return
				}
			}
		}
	}

	// ② TP(익절) 체결 → 포지션 종료 + STOP_MARKET 조건부 주문 포함 모든 주문 취소
	if u.OrderType == "TAKE_PROFIT_MARKET" && u.Status == "FILLED" && u.ClosePosition {
		log.Printf("🎉 [TAKE PROFIT] TP order executed!")
		log.Printf("   Position Closed: %s (%s)", u.PositionSide, u.Side)
		log.Printf("   Exit Price: %.2f", u.AvgPrice)
		log.Printf("   Quantity: %.8f", u.ExecutedQty)
		log.Printf("   OrderID: %d", u.OrderID)
		log.Println()
		// 모든 주문 정리 (STOP_MARKET 조건부 주문 포함)
		ts.onPositionClosed(u.PositionSide)

		// 정리 후 자동 재시작 시도 (비동기)
		go ts.tryRestartIfFlat()
		return
	}

	// ③ SL(손절) 체결 → 포지션 종료 + STOP_MARKET 조건부 주문 포함 모든 주문 취소
	if u.OrderType == "STOP_MARKET" && u.Status == "FILLED" && u.ClosePosition {
		log.Printf("🛑 [STOP LOSS] SL order executed!")
		log.Printf("   Position Closed: %s (%s)", u.PositionSide, u.Side)
		log.Printf("   Exit Price: %.2f", u.AvgPrice)
		log.Printf("   Quantity: %.8f", u.ExecutedQty)
		log.Printf("   OrderID: %d", u.OrderID)
		log.Println()
		// 모든 주문 정리 (STOP_MARKET 조건부 주문 포함)
		ts.onPositionClosed(u.PositionSide)
		// 정리 후 자동 재시작 시도 (비동기)
		go ts.tryRestartIfFlat()
		return
	}

	// ④ 기타 주문 상태 (NEW, CANCELED 등)
	if u.Status == "NEW" {
		log.Printf("📝 [NEW ORDER] %s order placed", u.OrderType)
	} else if u.Status == "CANCELED" {
		log.Printf("❌ [CANCELED] %s order cancelled", u.OrderType)
	} else if u.Status == "EXPIRED" {
		log.Printf("⏰ [EXPIRED] %s order expired", u.OrderType)
	}
}

// STOP_MARKET 체결 이후: 반대 포지션 추가 + TP/SL + 다음 조건부 주문 세팅
func (ts *TradingService) onConditionalEntryFilled(u OrderUpdate) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	// 체결 정보
	filledSide := u.Side              // "BUY" or "SELL"
	newPositionSide := u.PositionSide // "LONG" or "SHORT"
	filledPrice := u.AvgPrice
	filledQty := u.ExecutedQty

	// 이미 포지션이 없다면 2회차가 아닌 1회차처럼 처리
	currentCount := 0
	totalInvestment := 0.0
	var entries []Entry
	if ts.position != nil {
		currentCount = ts.position.Count
		totalInvestment = ts.position.TotalInvestment
		entries = append(entries, ts.position.Entries...)
	}

	// 다음 회차 Count (1-based)
	nextCount := currentCount + 1
	// 배열 인덱스는 0-based이므로 nextCount - 1
	nextMargin := ts.safeEntryMargin(nextCount - 1)

	// 새 진입 엔트리 추가
	entries = append(entries, Entry{
		Price:      filledPrice,
		Quantity:   filledQty,
		MarginUsed: nextMargin,
		Side:       filledSide,
		Time:       time.Now(),
	})

	// 새 진입 포지션 정보 업데이트
	// 주의: Hedge Mode에서는 LONG과 SHORT이 동시 존재하지만,
	// 로컬에서는 가장 최근 진입한 포지션만 추적 (다음 조건부 주문 방향 결정용)
	ts.position = &Position{
		Symbol:          ts.config.Strategy.Symbol,
		Side:            filledSide,
		PositionSide:    newPositionSide,
		Count:           nextCount,
		TotalQuantity:   filledQty,
		TotalInvestment: totalInvestment + nextMargin,
		AvgPrice:        filledPrice,
		Entries:         entries,
	}

	log.Printf("✅ [Round %d/%d] STOP_MARKET filled → Opened %s (%s) at %.8f, qty=%.8f, margin=%.2f USDT",
		nextCount, ts.config.Strategy.MaxPositions, filledSide, newPositionSide, filledPrice, filledQty, nextMargin)

	// ⭐ 포지션 진입 직후 약간의 대기 (거래소 동기화 시간)
	ts.mu.Unlock()
	time.Sleep(1500 * time.Millisecond)
	ts.mu.Lock()

	// ⭐ 거래소에서 실제 포지션 및 TP/SL 주문 상태 검증 후 없으면 재설정
	log.Printf("🔍 Verifying TP/SL orders for %s (%s)...", ts.position.Symbol, ts.position.PositionSide)
	if err := ts.verifyAndEnsureTPSL(ts.position); err != nil {
		log.Printf("❌ verifyAndEnsureTPSL after conditional fill failed: %v", err)
	}

	// ⭐⭐ 추가: 반대쪽 포지션(1회차)에도 TP/SL이 있는지 확인
	// Hedge Mode에서는 LONG과 SHORT이 동시에 존재할 수 있음
	// 단, 방금 설정한 포지션은 제외
	oppositePositionSide := OtherSide(newPositionSide)

	// 방금 설정한 포지션이 아닌 경우에만 확인
	if oppositePositionSide != newPositionSide {
		log.Printf("🔍 Verifying TP/SL orders for opposite position %s (%s)...", ts.position.Symbol, oppositePositionSide)
		if err := ts.verifyAndEnsureTPSLForSide(ts.position.Symbol, oppositePositionSide); err != nil {
			log.Printf("❌ verifyAndEnsureTPSLForSide (opposite) failed: %v", err)
		}
	}

	// 다음 회차 조건부 주문(다시 '반대 방향') 세팅
	if err := ts.setNextEntry(ts.position); err != nil {
		log.Printf("❌ setNextEntry after conditional fill failed: %v", err)
	}
}

// 다음 회차 마진 안전 조회 (배열 오버런 방지)
func (ts *TradingService) safeEntryMargin(index int) float64 {
	if index < 0 {
		return 0
	}
	if index >= len(ts.entryMargins) {
		// 최대 회차 초과 시 마지막 회차 금액을 재사용(혹은 0 반환 등 정책 선택)
		return ts.entryMargins[len(ts.entryMargins)-1]
	}
	return ts.entryMargins[index]
}

// ensureTPSL: 해당 포지션에 TP/SL 이 없는 경우 즉시 세팅 (로컬 상태 기준)
func (ts *TradingService) ensureTPSL(position *Position) error {
	// 이미 둘 다 있으면 패스
	if position.TPOrderID != "" && position.SLOrderID != "" {
		return nil
	}

	log.Printf("🧷 No TP/SL detected for %s (%s). Setting TP/SL now...",
		position.Symbol, position.PositionSide)

	if err := ts.setTPSL(position); err != nil {
		return fmt.Errorf("ensureTPSL failed: %w", err)
	}

	// (응답으로 ID 채우지 않는 래퍼면) 중복 재설정 방지 마커
	if position.TPOrderID == "" {
		position.TPOrderID = fmt.Sprintf("tp-set-%d", time.Now().UnixNano())
	}
	if position.SLOrderID == "" {
		position.SLOrderID = fmt.Sprintf("sl-set-%d", time.Now().UnixNano())
	}

	return nil
}

// verifyAndEnsureTPSL: 거래소에서 실제 TP/SL 주문을 확인하고 없으면 재설정
func (ts *TradingService) verifyAndEnsureTPSL(position *Position) error {
	if position == nil {
		return fmt.Errorf("position is nil")
	}

	symbol := position.Symbol
	positionSide := position.PositionSide

	// 거래소에서 현재 미체결 주문 조회
	openOrders, err := ts.api.GetOpenOrders(symbol)
	if err != nil {
		return fmt.Errorf("failed to get open orders: %w", err)
	}

	// TP/SL 주문 존재 여부 확인
	hasTP := false
	hasSL := false

	for _, order := range openOrders {
		// 현재 포지션 사이드와 일치하는 주문만 확인
		if order.PositionSide != positionSide {
			continue
		}

		// TAKE_PROFIT_MARKET 주문 확인
		if order.Type == "TAKE_PROFIT_MARKET" {
			hasTP = true
			log.Printf("   ✅ TP order found: OrderID=%d, StopPrice=%.2f", 
				order.OrderID, order.StopPrice)
		}

		// STOP_MARKET 주문 중 청산 주문만 확인 (ClosePosition=true or ReduceOnly=true)
		if order.Type == "STOP_MARKET" && (order.ClosePosition || order.ReduceOnly) {
			hasSL = true
			log.Printf("   ✅ SL order found: OrderID=%d, StopPrice=%.2f", 
				order.OrderID, order.StopPrice)
		}
	}

	// TP/SL이 모두 존재하면 OK
	if hasTP && hasSL {
		log.Printf("   ✅ Both TP and SL orders verified for %s (%s)", symbol, positionSide)
		return nil
	}

	// 하나라도 없으면 재설정
	if !hasTP {
		log.Printf("   ⚠️  TP order NOT found for %s (%s)", symbol, positionSide)
	}
	if !hasSL {
		log.Printf("   ⚠️  SL order NOT found for %s (%s)", symbol, positionSide)
	}

	log.Printf("   🔧 Re-setting TP/SL orders...")

	// TP/SL 재설정
	if err := ts.setTPSL(position); err != nil {
		return fmt.Errorf("failed to re-set TP/SL: %w", err)
	}

	log.Printf("   ✅ TP/SL orders re-set successfully for %s (%s)", symbol, positionSide)

	// 재설정 마커 업데이트
	position.TPOrderID = fmt.Sprintf("tp-verify-%d", time.Now().UnixNano())
	position.SLOrderID = fmt.Sprintf("sl-verify-%d", time.Now().UnixNano())

	return nil
}

// verifyAndEnsureTPSLForSide: 특정 PositionSide의 TP/SL을 확인하고 없으면 재설정 (거래소 포지션 기반)
func (ts *TradingService) verifyAndEnsureTPSLForSide(symbol string, positionSide string) error {
	// 거래소에서 해당 PositionSide의 포지션 조회
	posInfo, err := ts.api.GetPosition(symbol)
	if err != nil {
		return fmt.Errorf("get position info failed: %w", err)
	}

	// 해당 PositionSide의 포지션이 있는지 확인
	var targetPosition *binance.UserPosition
	for i := range posInfo {
		if posInfo[i].PositionSide == positionSide && math.Abs(posInfo[i].PositionAmt) > 0 {
			targetPosition = posInfo[i]
			break
		}
	}

	if targetPosition == nil {
		log.Printf("   ℹ️ No open position for %s (%s). Skipping TP/SL check.", symbol, positionSide)
		return nil
	}

	log.Printf("   🔍 Found open position: %s (%s), Qty=%.8f, EntryPrice=%.2f",
		symbol, positionSide, math.Abs(targetPosition.PositionAmt), targetPosition.EntryPrice)

	// 거래소에서 현재 미체결 주문 조회
	openOrders, err := ts.api.GetOpenOrders(symbol)
	if err != nil {
		return fmt.Errorf("failed to get open orders: %w", err)
	}

	// TP/SL 주문 존재 여부 확인
	hasTP := false
	hasSL := false

	for _, order := range openOrders {
		if order.PositionSide != positionSide {
			continue
		}

		if order.Type == "TAKE_PROFIT_MARKET" {
			hasTP = true
			log.Printf("   ✅ TP order found: OrderID=%d, StopPrice=%.2f", 
				order.OrderID, order.StopPrice)
		}

		if order.Type == "STOP_MARKET" && (order.ClosePosition || order.ReduceOnly) {
			hasSL = true
			log.Printf("   ✅ SL order found: OrderID=%d, StopPrice=%.2f", 
				order.OrderID, order.StopPrice)
		}
	}

	// TP/SL이 모두 존재하면 OK
	if hasTP && hasSL {
		log.Printf("   ✅ Both TP and SL orders verified for %s (%s)", symbol, positionSide)
		return nil
	}

	// 하나라도 없으면 재설정
	if !hasTP {
		log.Printf("   ⚠️  TP order NOT found for %s (%s)", symbol, positionSide)
	}
	if !hasSL {
		log.Printf("   ⚠️  SL order NOT found for %s (%s)", symbol, positionSide)
	}

	log.Printf("   🔧 Re-setting TP/SL orders for %s (%s)...", symbol, positionSide)

	// TP/SL 재설정을 위한 임시 Position 객체 생성
	tempPosition := &Position{
		Symbol:        symbol,
		PositionSide:  positionSide,
		TotalQuantity: math.Abs(targetPosition.PositionAmt),
		AvgPrice:      targetPosition.EntryPrice,
	}

	// TP/SL 설정
	if err := ts.setTPSL(tempPosition); err != nil {
		return fmt.Errorf("failed to re-set TP/SL for %s (%s): %w", symbol, positionSide, err)
	}

	log.Printf("   ✅ TP/SL orders re-set successfully for %s (%s)", symbol, positionSide)

	return nil
}

// 포지션 종료 후 정리 로직(반대 포지션 청산 + 미체결 취소)
func (ts *TradingService) onPositionClosed(closedSide string) {
	// ⭐ 먼저 로컬 상태를 즉시 비워서 checkPositionStatus가 멈추도록 함
	ts.mu.Lock()
	symbol := ts.config.Strategy.Symbol
	ts.position = nil
	ts.mu.Unlock()
	
	log.Printf("🧹 Position closed detected: %s (%s). Running cleanup...", symbol, closedSide)

	// 약간의 지연 (거래소 상태 동기화 대기)
	time.Sleep(500 * time.Millisecond)

	// 1) 먼저 모든 미체결 주문 취소 (TP/SL, STOP_MARKET 조건부 주문 모두 포함)
	log.Printf("🗑️  [Step 1/4] Cancelling all open orders (including STOP_MARKET conditional orders)...")
	if err := ts.cancelAllOpenOrdersWithRetry(symbol); err != nil {
		log.Printf("❌ cancelAllOpenOrdersWithRetry failed: %v", err)
	} else {
		log.Printf("✅ All open orders cancelled for %s", symbol)
	}

	// 2) 주문 취소 반영 대기
	time.Sleep(1000 * time.Millisecond)

	// 3) 반대쪽 포지션이 있는지 검사 후 있으면 강제 청산
	log.Printf("🔍 [Step 2/4] Checking for opposite position...")
	if err := ts.liquidateOppositeIfAny(symbol, closedSide); err != nil {
		log.Printf("❌ liquidateOppositeIfAny failed: %v", err)
	}

	// 4) 반대 포지션 청산 반영 대기
	time.Sleep(800 * time.Millisecond)

	// 5) 모든 주문 다시 한번 강제 취소 (STOP_MARKET 조건부 주문 확실히 제거)
	log.Printf("🗑️  [Step 3/4] Re-cancelling all remaining orders (ensuring STOP_MARKET removal)...")
	if err := ts.cancelAllOpenOrdersWithRetry(symbol); err != nil {
		log.Printf("❌ Second cancelAllOpenOrdersWithRetry failed: %v", err)
	}

	// 6) 최종 검증
	time.Sleep(500 * time.Millisecond)
	log.Printf("🔍 [Step 4/4] Final verification of open orders...")
	if err := ts.verifyAllOrdersCancelled(symbol); err != nil {
		log.Printf("⚠️  Some orders may still remain: %v", err)
		// 마지막 강제 취소 시도 (개별 주문 취소)
		log.Printf("🗑️  Attempting final cleanup with individual order cancellation...")
		if err := ts.forceCancelRemainingOrders(symbol); err != nil {
			log.Printf("❌ forceCancelRemainingOrders failed: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
		
		// 최종 재검증
		log.Printf("🔍 Final re-verification...")
		if err := ts.verifyAllOrdersCancelled(symbol); err != nil {
			log.Printf("⚠️  WARNING: Some orders STILL remain after all cleanup attempts: %v", err)
		}
	}
	
	log.Printf("✅ Cleanup completed for %s", symbol)
}

// 반대 사이드 포지션이 남아 있으면 마켓 reduceOnly로 청산
func (ts *TradingService) liquidateOppositeIfAny(symbol, closedSide string) error {
	// closedSide: "LONG" 또는 "SHORT"
	opp := OtherSide(closedSide)

	// --- 거래소에서 현재 포지션 수량 조회 ---
	posInfo, err := ts.api.GetPosition(symbol)
	if err != nil {
		return fmt.Errorf("get position info failed: %w", err)
	}

	// opp 사이드 보유 수량 확인 (PositionAmt != 0인 것만)
	var oppQty float64
	for _, pos := range posInfo {
		if pos.PositionSide == opp && math.Abs(pos.PositionAmt) > 0 {
			oppQty = math.Abs(pos.PositionAmt)
			log.Printf("🔍 Found opposite position: %s with qty=%.8f", opp, oppQty)
			break
		}
	}

	if oppQty <= 0 {
		log.Printf("ℹ️ No opposite position remains (%s).", opp)
		return nil
	}

	// opp 사이드 청산을 위한 주문 방향 결정
	// LONG 청산은 SELL, SHORT 청산은 BUY
	side := "SELL"
	if opp == "SHORT" {
		side = "BUY"
	}

	// 마켓 reduceOnly로 청산
	log.Printf("🔻 Liquidating opposite side: %s qty=%.8f by %s MARKET reduceOnly", opp, oppQty, side)
	_, err = ts.api.MarketOrder(binance.OrderParams{
		Symbol:       symbol,
		PositionSide: opp,    // "LONG" or "SHORT"
		Side:         side,   // "SELL" or "BUY"
		Quantity:     oppQty, // 전량
		ReduceOnly:   true,
	})
	if err != nil {
		return fmt.Errorf("opposite liquidation failed: %w", err)
	}
	log.Printf("✅ Opposite side liquidated: %s", opp)
	return nil
}

// 심볼의 모든 미체결을 취소
func (ts *TradingService) cancelAllOpenOrders(symbol string) error {
	if err := ts.api.CancelAllOpenOrders(symbol); err != nil {
		return err
	}
	return nil
}

// ====== ⬇️ 자동 재시작 관련 로직 추가 ⬇️ ======

// 정리 이후 완전히 평탄화(포지션 0, 미체결 0) 되었는지 확인
func (ts *TradingService) isCompletelyFlat() (bool, error) {
	symbol := ts.config.Strategy.Symbol

	// 1) 거래소 포지션 확인 (LONG/SHORT 모두 0)
	posInfo, err := ts.api.GetPosition(symbol)
	if err != nil {
		return false, fmt.Errorf("get position failed: %w", err)
	}
	
	// hasPosition := false
	for _, p := range posInfo {
		if math.Abs(p.PositionAmt) > 0 {
			log.Printf("⚠️  Position still exists: %s PositionSide=%s, Amt=%.8f", 
				p.Symbol, p.PositionSide, p.PositionAmt)
			// hasPosition = true
			// 포지션을 정리합니다. 
			if err := ts.liquidateOppositeIfAny(symbol, p.PositionSide); err != nil {
				log.Printf("❌ liquidateOppositeIfAny failed: %v", err)
			}else{
				log.Printf("✅ Opposite side liquidated")
			}
		}
	}

	// if hasPosition {		
	// 	return false, nil
	// }

	// 2) 미체결 주문 확인 (0)
	openOrders, err := ts.api.GetOpenOrders(symbol)
	if err != nil {
		return false, fmt.Errorf("get open orders failed: %w", err)
	}
	if len(openOrders) > 0 {
		log.Printf("⚠️  %d open orders still exist:", len(openOrders))
		for _, order := range openOrders {
			log.Printf("   - OrderID: %d, Type: %s, Side: %s, PositionSide: %s",
				order.OrderID, order.Type, order.Side, order.PositionSide)
		}
		return false, nil
	}

	log.Printf("✅ Completely flat: No positions and no open orders")
	return true, nil
}

// 완전 평탄화면, 처음부터 다시 시작
func (ts *TradingService) tryRestartIfFlat() {
	ts.mu.Lock()
	if ts.restarting || !ts.running {
		ts.mu.Unlock()
		return
	}
	ts.restarting = true
	ts.mu.Unlock()

	defer func() {
		ts.mu.Lock()
		ts.restarting = false
		ts.mu.Unlock()
	}()

	log.Printf("🔍 Checking if ready to restart...")

	// 초기 지연 (거래소 상태 동기화 대기)
	time.Sleep(1500 * time.Millisecond)

	// 최대 5번 시도 (총 10초)
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			log.Printf("🔄 Retry %d/%d checking if flat...", i+1, maxRetries)
			time.Sleep(2 * time.Second)
		}

		ok, err := ts.isCompletelyFlat()
		if err != nil {
			log.Printf("❌ isCompletelyFlat error: %v", err)
			if i == maxRetries-1 {
				return
			}
			continue
		}
		
		if ok {
			log.Printf("✅ Confirmed flat! Proceeding with restart...")
			break
		}
		
		if i == maxRetries-1 {
			log.Printf("⏸️ Not completely flat after %d checks, skip restart.", maxRetries)
			return
		}
	}

	log.Printf("🔁 All clear (flat). Restarting from scratch...")

	// 내부 상태 재설정
	ts.mu.Lock()
	ts.position = nil
	ts.mu.Unlock()

	log.Printf("🔁 All clear (flat). Restarting from scratch...")
	// 모든 미체결 정리 
	if err := ts.forceCancelRemainingOrders(ts.config.Strategy.Symbol); err != nil {
		log.Printf("❌ forceCancelRemainingOrders failed: %v", err)
	}else{
		log.Printf("✅ All open orders cancelled")
	}

	// 가격이 준비될 때까지 대기 (최대 10초)
	deadline := time.Now().Add(10 * time.Second)
	for {
		ts.mu.RLock()
		priceReady := ts.currentPrice > 0
		ts.mu.RUnlock()
		if priceReady || time.Now().After(deadline) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}

	// 초기 진입 재실행
	if err := ts.initialEntry(); err != nil {
		log.Printf("❌ restart initialEntry failed: %v", err)
		return
	}
	log.Printf("✅ Restarted successfully from initial entry.")
}

// ====== ⬆️ 자동 재시작 관련 로직 추가 끝 ⬆️ ======

// cancelAllOpenOrdersWithRetry 모든 미체결 주문 취소 (재시도 포함)
func (ts *TradingService) cancelAllOpenOrdersWithRetry(symbol string) error {
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		if err := ts.api.CancelAllOpenOrders(symbol); err != nil {
			log.Printf("⚠️  Retry %d/%d: CancelAllOpenOrders failed: %v", i+1, maxRetries, err)
			time.Sleep(300 * time.Millisecond)
			continue
		}
		return nil
	}
	return fmt.Errorf("failed to cancel all orders after %d retries", maxRetries)
}

// verifyAllOrdersCancelled 모든 주문이 취소되었는지 확인
func (ts *TradingService) verifyAllOrdersCancelled(symbol string) error {
	openOrders, err := ts.api.GetOpenOrders(symbol)
	if err != nil {
		return fmt.Errorf("get open orders failed: %w", err)
	}

	if len(openOrders) == 0 {
		log.Printf("✅ Verified: No open orders remaining for %s", symbol)
		return nil
	}

	// 남아있는 주문 로깅
	log.Printf("⚠️  Found %d remaining orders:", len(openOrders))
	for _, order := range openOrders {
		log.Printf("   - OrderID: %d, Type: %s, Side: %s, PositionSide: %s, StopPrice: %.2f",
			order.OrderID, order.Type, order.Side, order.PositionSide, order.StopPrice)
	}

	return fmt.Errorf("%d orders were still open after cancellation", len(openOrders))
}

// forceCancelRemainingOrders 남아있는 주문을 개별적으로 강제 취소
func (ts *TradingService) forceCancelRemainingOrders(symbol string) error {
	openOrders, err := ts.api.GetOpenOrders(symbol)
	if err != nil {
		return fmt.Errorf("get open orders failed: %w", err)
	}

	if len(openOrders) == 0 {
		log.Printf("✅ No orders to cancel")
		return nil
	}

	log.Printf("🔨 Force cancelling %d remaining orders individually...", len(openOrders))
	
	cancelledCount := 0
	failedCount := 0

	for _, order := range openOrders {
		orderIDStr := fmt.Sprintf("%d", order.OrderID)
		log.Printf("   Cancelling Order %d (Type: %s, PositionSide: %s)...", 
			order.OrderID, order.Type, order.PositionSide)
		
		if err := ts.api.CancelOrder(symbol, orderIDStr); err != nil {
			log.Printf("   ❌ Failed to cancel order %d: %v", order.OrderID, err)
			failedCount++
		} else {
			log.Printf("   ✅ Cancelled order %d", order.OrderID)
			cancelledCount++
		}
		
		// API 호출 제한 방지
		time.Sleep(100 * time.Millisecond)
	}

	log.Printf("📊 Cancellation result: %d cancelled, %d failed", cancelledCount, failedCount)

	if failedCount > 0 {
		return fmt.Errorf("%d orders failed to cancel", failedCount)
	}

	return nil
}
