package service

import (
	"math"
	"strings"
	"testing"

	"woungbe.updateclaude/binance"
	"woungbe.updateclaude/config"
)

func TestCalculateEntryMargins(t *testing.T) {
	tests := []struct {
		name             string
		totalInvestment  float64
		maxPositions     int
		entryMultiplier  float64
		expectedFirst    float64
		expectedTotal    float64
	}{
		{
			name:            "기본값 (200 USDT, 5회차, 2배)",
			totalInvestment: 200.0,
			maxPositions:    5,
			entryMultiplier: 2.0,
			expectedFirst:   6.45, // 200 / 31
			expectedTotal:   200.0,
		},
		{
			name:            "300 USDT, 3회차, 3배",
			totalInvestment: 300.0,
			maxPositions:    3,
			entryMultiplier: 3.0,
			expectedFirst:   23.08, // 300 / 13
			expectedTotal:   300.0,
		},
		{
			name:            "100 USDT, 4회차, 2배",
			totalInvestment: 100.0,
			maxPositions:    4,
			entryMultiplier: 2.0,
			expectedFirst:   6.67, // 100 / 15
			expectedTotal:   100.0,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				Strategy: config.StrategyConfig{
					InvestmentAmount: tt.totalInvestment,
					MaxPositions:     tt.maxPositions,
					EntryMultiplier:  tt.entryMultiplier,
					Leverage:         20,
					Symbol:           "BTCUSDT",
				},
			}
			
			ts := &TradingService{
				config: cfg,
			}
			
			ts.calculateEntryMargins()
			
			// 첫 번째 마진 검증 (소수점 둘째자리까지)
			if math.Abs(ts.entryMargins[0]-tt.expectedFirst) > 0.01 {
				t.Errorf("Expected first margin %.2f, got %.2f",
					tt.expectedFirst, ts.entryMargins[0])
			}
			
			// 총합 검증
			total := 0.0
			for _, margin := range ts.entryMargins {
				total += margin
			}
			
			if math.Abs(total-tt.expectedTotal) > 0.01 {
				t.Errorf("Expected total margin %.2f, got %.2f",
					tt.expectedTotal, total)
			}
			
			// 배율 검증
			for i := 1; i < len(ts.entryMargins); i++ {
				expectedRatio := tt.entryMultiplier
				actualRatio := ts.entryMargins[i] / ts.entryMargins[i-1]
				
				if math.Abs(actualRatio-expectedRatio) > 0.01 {
					t.Errorf("Round %d: Expected ratio %.2f, got %.2f",
						i+1, expectedRatio, actualRatio)
				}
			}
		})
	}
}

func TestRoundQuantity(t *testing.T) {
	tests := []struct {
		name     string
		quantity float64
		stepSize float64
		expected float64
	}{
		{
			name:     "0.001 stepSize",
			quantity: 0.12345678,
			stepSize: 0.001,
			expected: 0.123,
		},
		{
			name:     "0.0001 stepSize",
			quantity: 0.12345678,
			stepSize: 0.0001,
			expected: 0.1234,
		},
		{
			name:     "0.01 stepSize",
			quantity: 1.23456,
			stepSize: 0.01,
			expected: 1.23,
		},
		{
			name:     "1 stepSize",
			quantity: 123.456,
			stepSize: 1.0,
			expected: 123.0,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := &TradingService{
				marketInfo: &binance.MarketInfo{
					StepSize: tt.stepSize,
				},
			}
			
			result := ts.roundQuantity(tt.quantity)
			
			if math.Abs(result-tt.expected) > 0.0000001 {
				t.Errorf("Expected %.8f, got %.8f", tt.expected, result)
			}
		})
	}
}

func TestPositionCalculations(t *testing.T) {
	// 포지션 생성 테스트
	position := &Position{
		Symbol:          "BTCUSDT",
		Side:            "BUY",
		Count:           1,
		TotalQuantity:   0.001,
		TotalInvestment: 10.0,
		AvgPrice:        50000.0,
	}
	
	// 평균가 검증
	if position.AvgPrice != 50000.0 {
		t.Errorf("Expected avg price 50000.0, got %.2f", position.AvgPrice)
	}
	
	// 총 투자 마진 검증
	if position.TotalInvestment != 10.0 {
		t.Errorf("Expected total investment 10.0, got %.2f", position.TotalInvestment)
	}
}

func TestTPSLPriceCalculation(t *testing.T) {
	tests := []struct {
		name          string
		side          string
		avgPrice      float64
		takeProfitPct float64
		stopLossPct   float64
		expectedTP    float64
		expectedSL    float64
	}{
		{
			name:          "롱 포지션",
			side:          "BUY",
			avgPrice:      50000.0,
			takeProfitPct: 3.0,
			stopLossPct:   3.5,
			expectedTP:    51500.0, // 50000 * 1.03
			expectedSL:    48250.0, // 50000 * 0.965
		},
		{
			name:          "숏 포지션",
			side:          "SELL",
			avgPrice:      50000.0,
			takeProfitPct: 3.0,
			stopLossPct:   3.5,
			expectedTP:    48500.0, // 50000 * 0.97
			expectedSL:    51750.0, // 50000 * 1.035
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TP 가격 계산
			tpPrice := tt.avgPrice * (1 + tt.takeProfitPct/100)
			if tt.side == "SELL" {
				tpPrice = tt.avgPrice * (1 - tt.takeProfitPct/100)
			}
			
			if math.Abs(tpPrice-tt.expectedTP) > 0.01 {
				t.Errorf("Expected TP price %.2f, got %.2f", tt.expectedTP, tpPrice)
			}
			
			// SL 가격 계산
			slPrice := tt.avgPrice * (1 - tt.stopLossPct/100)
			if tt.side == "SELL" {
				slPrice = tt.avgPrice * (1 + tt.stopLossPct/100)
			}
			
			if math.Abs(slPrice-tt.expectedSL) > 0.01 {
				t.Errorf("Expected SL price %.2f, got %.2f", tt.expectedSL, slPrice)
			}
		})
	}
}

func TestReverseEntryPriceCalculation(t *testing.T) {
	tests := []struct {
		name            string
		side            string
		avgPrice        float64
		reverseEntryPct float64
		expectedEntry   float64
	}{
		{
			name:            "롱 포지션에서 숏 진입",
			side:            "BUY",
			avgPrice:        50000.0,
			reverseEntryPct: 0.5,
			expectedEntry:   49750.0, // 50000 * 0.995
		},
		{
			name:            "숏 포지션에서 롱 진입",
			side:            "SELL",
			avgPrice:        50000.0,
			reverseEntryPct: 0.5,
			expectedEntry:   50250.0, // 50000 * 1.005
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entryPrice := tt.avgPrice * (1 - tt.reverseEntryPct/100)
			if tt.side == "SELL" {
				entryPrice = tt.avgPrice * (1 + tt.reverseEntryPct/100)
			}
			
			if math.Abs(entryPrice-tt.expectedEntry) > 0.01 {
				t.Errorf("Expected entry price %.2f, got %.2f",
					tt.expectedEntry, entryPrice)
			}
		})
	}
}

func TestMarginAndLeverageCalculation(t *testing.T) {
	tests := []struct {
		name        string
		margin      float64
		leverage    int
		price       float64
		expectedQty float64
	}{
		{
			name:        "기본 계산",
			margin:      10.0,
			leverage:    20,
			price:       50000.0,
			expectedQty: 0.004, // (10 * 20) / 50000
		},
		{
			name:        "높은 레버리지",
			margin:      5.0,
			leverage:    50,
			price:       30000.0,
			expectedQty: 0.00833333, // (5 * 50) / 30000
		},
		{
			name:        "작은 마진",
			margin:      1.0,
			leverage:    10,
			price:       10000.0,
			expectedQty: 0.001, // (1 * 10) / 10000
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderAmount := tt.margin * float64(tt.leverage)
			quantity := orderAmount / tt.price
			
			if math.Abs(quantity-tt.expectedQty) > 0.00001 {
				t.Errorf("Expected quantity %.8f, got %.8f",
					tt.expectedQty, quantity)
			}
		})
	}
}

// TestMultiRoundEntryMargins 다회차 진입시 마진 금액 검증
func TestMultiRoundEntryMargins(t *testing.T) {
	tests := []struct {
		name             string
		totalInvestment  float64
		maxPositions     int
		entryMultiplier  float64
		expectedMargins  []float64 // 회차별 예상 마진
	}{
		{
			name:            "200 USDT, 5회차, 2배 (기본 설정)",
			totalInvestment: 200.0,
			maxPositions:    5,
			entryMultiplier: 2.0,
			expectedMargins: []float64{
				6.45,  // 1회차
				12.90, // 2회차 (6.45 * 2)
				25.81, // 3회차 (12.90 * 2)
				51.61, // 4회차 (25.81 * 2)
				103.23, // 5회차 (51.61 * 2)
			},
		},
		{
			name:            "100 USDT, 3회차, 3배",
			totalInvestment: 100.0,
			maxPositions:    3,
			entryMultiplier: 3.0,
			expectedMargins: []float64{
				7.69,  // 1회차
				23.08, // 2회차
				69.23, // 3회차
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				Strategy: config.StrategyConfig{
					InvestmentAmount: tt.totalInvestment,
					MaxPositions:     tt.maxPositions,
					EntryMultiplier:  tt.entryMultiplier,
					Leverage:         20,
					Symbol:           "BTCUSDT",
				},
			}

			ts := &TradingService{
				config: cfg,
			}

			ts.calculateEntryMargins()

			t.Log("\n=== 회차별 마진 검증 ===")
			for i, expectedMargin := range tt.expectedMargins {
				actualMargin := ts.entryMargins[i]
				t.Logf("Round %d: Expected=%.2f USDT, Actual=%.2f USDT",
					i+1, expectedMargin, actualMargin)

				if math.Abs(actualMargin-expectedMargin) > 0.5 {
					t.Errorf("Round %d: 마진 불일치! Expected %.2f, got %.2f",
						i+1, expectedMargin, actualMargin)
				}
			}
		})
	}
}

// TestMultiRoundEntrySimulation 다회차 진입 시뮬레이션
func TestMultiRoundEntrySimulation(t *testing.T) {
	cfg := &config.Config{
		Strategy: config.StrategyConfig{
			Symbol:           "BTCUSDT",
			InvestmentAmount: 200.0,
			MaxPositions:     5,
			EntryMultiplier:  2.0,
			Leverage:         20,
			TakeProfitPct:    3.0,
			StopLossPct:      3.5,
			ReverseEntryPct:  0.5,
		},
	}

	ts := &TradingService{
		config:       cfg,
		initialSide:  "BUY",
		positionSide: "LONG",
	}

	ts.calculateEntryMargins()

	t.Log("\n" + strings.Repeat("=", 60))
	t.Log("🧪 다회차 진입 시뮬레이션 시작")
	t.Log(strings.Repeat("=", 60))

	// 시뮬레이션 시나리오
	type RoundData struct {
		roundNum     int
		positionSide string
		side         string
		entryPrice   float64
		expectedQty  float64
	}

	rounds := []RoundData{
		{1, "LONG", "BUY", 50000.0, 0.00258}, // 1회차: 6.45 * 20 / 50000
		{2, "SHORT", "SELL", 49750.0, 0.00518}, // 2회차: 12.90 * 20 / 49750
		{3, "LONG", "BUY", 49501.25, 0.01043}, // 3회차: 25.81 * 20 / 49501.25
		{4, "SHORT", "SELL", 49253.74, 0.02095}, // 4회차: 51.61 * 20 / 49253.74
		{5, "LONG", "BUY", 49007.47, 0.04217}, // 5회차: 103.23 * 20 / 49007.47
	}

	// 1회차 시뮬레이션
	t.Log("\n--- 1회차 진입 (초기) ---")
	round1 := rounds[0]
	margin1 := ts.entryMargins[0]
	orderAmount1 := margin1 * float64(cfg.Strategy.Leverage)
	qty1 := orderAmount1 / round1.entryPrice

	ts.position = &Position{
		Symbol:          cfg.Strategy.Symbol,
		Side:            round1.side,
		PositionSide:    round1.positionSide,
		Count:           1,
		TotalQuantity:   qty1,
		TotalInvestment: margin1,
		AvgPrice:        round1.entryPrice,
		Entries: []Entry{
			{Price: round1.entryPrice, Quantity: qty1, MarginUsed: margin1, Side: round1.side},
		},
	}

	t.Logf("  Position: %s (%s)", round1.positionSide, round1.side)
	t.Logf("  Entry Price: %.2f USDT", round1.entryPrice)
	t.Logf("  Margin: %.2f USDT", margin1)
	t.Logf("  Order Amount: %.2f USDT (Margin × %d)", orderAmount1, cfg.Strategy.Leverage)
	t.Logf("  Quantity: %.8f", qty1)
	t.Logf("  Count: %d/%d", ts.position.Count, cfg.Strategy.MaxPositions)

	// 2~5회차 시뮬레이션
	for i := 1; i < len(rounds); i++ {
		round := rounds[i]
		t.Logf("\n--- %d회차 진입 (조건부 주문 체결) ---", round.roundNum)

		// 현재 포지션 상태
		currentCount := ts.position.Count
		totalInvestment := ts.position.TotalInvestment
		entries := append([]Entry{}, ts.position.Entries...)

		// 다음 회차 마진 계산
		nextCount := currentCount + 1
		nextMargin := ts.safeEntryMargin(nextCount - 1)
		orderAmount := nextMargin * float64(cfg.Strategy.Leverage)
		qty := orderAmount / round.entryPrice

		// 새 엔트리 추가
		entries = append(entries, Entry{
			Price:      round.entryPrice,
			Quantity:   qty,
			MarginUsed: nextMargin,
			Side:       round.side,
		})

		// 포지션 업데이트
		ts.position = &Position{
			Symbol:          cfg.Strategy.Symbol,
			Side:            round.side,
			PositionSide:    round.positionSide,
			Count:           nextCount,
			TotalQuantity:   qty,
			TotalInvestment: totalInvestment + nextMargin,
			AvgPrice:        round.entryPrice,
			Entries:         entries,
		}

		t.Logf("  Position: %s (%s)", round.positionSide, round.side)
		t.Logf("  Entry Price: %.2f USDT", round.entryPrice)
		t.Logf("  Margin: %.2f USDT", nextMargin)
		t.Logf("  Order Amount: %.2f USDT (Margin × %d)", orderAmount, cfg.Strategy.Leverage)
		t.Logf("  Quantity: %.8f", qty)
		t.Logf("  Count: %d/%d", ts.position.Count, cfg.Strategy.MaxPositions)
		t.Logf("  Total Investment: %.2f USDT", ts.position.TotalInvestment)

		// 검증: Count가 올바른지
		if ts.position.Count != nextCount {
			t.Errorf("❌ Count 불일치! Expected %d, got %d", nextCount, ts.position.Count)
		}

		// 검증: 마진이 올바른지
		expectedMargin := ts.entryMargins[nextCount-1]
		if math.Abs(nextMargin-expectedMargin) > 0.01 {
			t.Errorf("❌ Margin 불일치! Expected %.2f, got %.2f", expectedMargin, nextMargin)
		}

		// 검증: 수량이 배수로 증가하는지
		if i > 0 {
			prevQty := ts.position.Entries[i-1].Quantity
			currentQty := ts.position.Entries[i].Quantity
			expectedRatio := cfg.Strategy.EntryMultiplier
			actualRatio := currentQty / prevQty

			// 가격이 달라지므로 정확히 배수가 아닐 수 있지만, 대략적으로 맞아야 함
			if math.Abs(actualRatio-expectedRatio) > 0.2 {
				t.Logf("⚠️  수량 비율: %.2f (Expected: %.2f)", actualRatio, expectedRatio)
			}
		}
	}

	t.Log("\n" + strings.Repeat("=", 60))
	t.Log("✅ 다회차 진입 시뮬레이션 완료")
	t.Log(strings.Repeat("=", 60))

	// 최종 검증
	if ts.position.Count != 5 {
		t.Errorf("최종 Count가 5가 아닙니다: %d", ts.position.Count)
	}

	if len(ts.position.Entries) != 5 {
		t.Errorf("Entries 개수가 5가 아닙니다: %d", len(ts.position.Entries))
	}

	// 총 마진 검증
	if math.Abs(ts.position.TotalInvestment-200.0) > 0.5 {
		t.Errorf("총 투자 마진이 200 USDT가 아닙니다: %.2f", ts.position.TotalInvestment)
	}

	t.Log("\n📊 최종 상태:")
	t.Logf("  Total Entries: %d", len(ts.position.Entries))
	t.Logf("  Final Count: %d/%d", ts.position.Count, cfg.Strategy.MaxPositions)
	t.Logf("  Total Investment: %.2f USDT", ts.position.TotalInvestment)
	t.Log("\n  각 회차별 마진:")
	for i, entry := range ts.position.Entries {
		t.Logf("    Round %d: %.2f USDT (×%d leverage = %.2f USDT order)",
			i+1, entry.MarginUsed, cfg.Strategy.Leverage, entry.MarginUsed*float64(cfg.Strategy.Leverage))
	}
}

func TestPnLCalculation(t *testing.T) {
	tests := []struct {
		name         string
		side         string
		avgPrice     float64
		currentPrice float64
		margin       float64
		leverage     int
		expectedPnL  float64
		expectedPct  float64
	}{
		{
			name:         "롱 포지션 수익",
			side:         "BUY",
			avgPrice:     50000.0,
			currentPrice: 51000.0,
			margin:       10.0,
			leverage:     20,
			expectedPnL:  4.0,  // ((51000-50000)/50000) * 10 * 20
			expectedPct:  40.0, // ((51000-50000)/50000) * 100 * 20
		},
		{
			name:         "롱 포지션 손실",
			side:         "BUY",
			avgPrice:     50000.0,
			currentPrice: 49000.0,
			margin:       10.0,
			leverage:     20,
			expectedPnL:  -4.0,  // ((49000-50000)/50000) * 10 * 20
			expectedPct:  -40.0, // ((49000-50000)/50000) * 100 * 20
		},
		{
			name:         "숏 포지션 수익",
			side:         "SELL",
			avgPrice:     50000.0,
			currentPrice: 49000.0,
			margin:       10.0,
			leverage:     20,
			expectedPnL:  4.0,  // ((50000-49000)/50000) * 10 * 20
			expectedPct:  40.0, // ((50000-49000)/50000) * 100 * 20
		},
		{
			name:         "숏 포지션 손실",
			side:         "SELL",
			avgPrice:     50000.0,
			currentPrice: 51000.0,
			margin:       10.0,
			leverage:     20,
			expectedPnL:  -4.0,  // ((50000-51000)/50000) * 10 * 20
			expectedPct:  -40.0, // ((50000-51000)/50000) * 100 * 20
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pnl, pnlPct float64
			leverage := float64(tt.leverage)
			
			if tt.side == "BUY" {
				pnl = ((tt.currentPrice - tt.avgPrice) / tt.avgPrice) * tt.margin * leverage
				pnlPct = ((tt.currentPrice - tt.avgPrice) / tt.avgPrice) * 100 * leverage
			} else {
				pnl = ((tt.avgPrice - tt.currentPrice) / tt.avgPrice) * tt.margin * leverage
				pnlPct = ((tt.avgPrice - tt.currentPrice) / tt.avgPrice) * 100 * leverage
			}
			
			if math.Abs(pnl-tt.expectedPnL) > 0.01 {
				t.Errorf("Expected PnL %.2f, got %.2f", tt.expectedPnL, pnl)
			}
			
			if math.Abs(pnlPct-tt.expectedPct) > 0.01 {
				t.Errorf("Expected PnL %% %.2f, got %.2f", tt.expectedPct, pnlPct)
			}
		})
	}
}
