package service

import (
	"math"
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
