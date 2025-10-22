package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// 테스트용 환경변수 설정
	os.Setenv("BINANCE_API_KEY", "test_api_key")
	os.Setenv("BINANCE_API_SECRET", "test_api_secret")
	os.Setenv("BINANCE_TESTNET", "true")
	os.Setenv("DEFAULT_SYMBOL", "BTCUSDT")
	os.Setenv("DEFAULT_LEVERAGE", "10")
	
	// Strategy 설정
	os.Setenv("MARGIN_TYPE", "CROSSED")
	os.Setenv("STRATEGY_SYMBOL", "ETHUSDT")
	os.Setenv("STRATEGY_LEVERAGE", "25")
	os.Setenv("MAX_POSITIONS", "3")
	os.Setenv("ENTRY_MULTIPLIER", "3")
	os.Setenv("TAKE_PROFIT_PCT", "5.0")
	os.Setenv("STOP_LOSS_PCT", "4.0")
	os.Setenv("REVERSE_ENTRY_PCT", "1.0")
	os.Setenv("INVESTMENT_AMOUNT", "300")
	
	defer func() {
		// 테스트 후 환경변수 정리
		os.Unsetenv("BINANCE_API_KEY")
		os.Unsetenv("BINANCE_API_SECRET")
		os.Unsetenv("BINANCE_TESTNET")
		os.Unsetenv("DEFAULT_SYMBOL")
		os.Unsetenv("DEFAULT_LEVERAGE")
		os.Unsetenv("MARGIN_TYPE")
		os.Unsetenv("STRATEGY_SYMBOL")
		os.Unsetenv("STRATEGY_LEVERAGE")
		os.Unsetenv("MAX_POSITIONS")
		os.Unsetenv("ENTRY_MULTIPLIER")
		os.Unsetenv("TAKE_PROFIT_PCT")
		os.Unsetenv("STOP_LOSS_PCT")
		os.Unsetenv("REVERSE_ENTRY_PCT")
		os.Unsetenv("INVESTMENT_AMOUNT")
	}()
	
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	
	// 기본 설정 검증
	if cfg.BinanceAPIKey != "test_api_key" {
		t.Errorf("Expected API key 'test_api_key', got '%s'", cfg.BinanceAPIKey)
	}
	
	if cfg.BinanceAPISecret != "test_api_secret" {
		t.Errorf("Expected API secret 'test_api_secret', got '%s'", cfg.BinanceAPISecret)
	}
	
	if !cfg.BinanceTestnet {
		t.Error("Expected testnet to be true")
	}
	
	if cfg.DefaultSymbol != "BTCUSDT" {
		t.Errorf("Expected default symbol 'BTCUSDT', got '%s'", cfg.DefaultSymbol)
	}
	
	if cfg.DefaultLeverage != 10 {
		t.Errorf("Expected default leverage 10, got %d", cfg.DefaultLeverage)
	}
	
	// 전략 설정 검증
	if cfg.Strategy.MarginType != "CROSSED" {
		t.Errorf("Expected margin type 'CROSSED', got '%s'", cfg.Strategy.MarginType)
	}
	
	if cfg.Strategy.Symbol != "ETHUSDT" {
		t.Errorf("Expected strategy symbol 'ETHUSDT', got '%s'", cfg.Strategy.Symbol)
	}
	
	if cfg.Strategy.Leverage != 25 {
		t.Errorf("Expected strategy leverage 25, got %d", cfg.Strategy.Leverage)
	}
	
	if cfg.Strategy.MaxPositions != 3 {
		t.Errorf("Expected max positions 3, got %d", cfg.Strategy.MaxPositions)
	}
	
	if cfg.Strategy.EntryMultiplier != 3.0 {
		t.Errorf("Expected entry multiplier 3.0, got %.2f", cfg.Strategy.EntryMultiplier)
	}
	
	if cfg.Strategy.TakeProfitPct != 5.0 {
		t.Errorf("Expected take profit 5.0%%, got %.2f%%", cfg.Strategy.TakeProfitPct)
	}
	
	if cfg.Strategy.StopLossPct != 4.0 {
		t.Errorf("Expected stop loss 4.0%%, got %.2f%%", cfg.Strategy.StopLossPct)
	}
	
	if cfg.Strategy.ReverseEntryPct != 1.0 {
		t.Errorf("Expected reverse entry 1.0%%, got %.2f%%", cfg.Strategy.ReverseEntryPct)
	}
	
	if cfg.Strategy.InvestmentAmount != 300.0 {
		t.Errorf("Expected investment amount 300.0, got %.2f", cfg.Strategy.InvestmentAmount)
	}
}

func TestLoadConfigMissingAPIKey(t *testing.T) {
	// API 키 없이 테스트
	os.Unsetenv("BINANCE_API_KEY")
	os.Unsetenv("BINANCE_API_SECRET")
	
	_, err := LoadConfig()
	if err == nil {
		t.Error("Expected error when API key is missing, got nil")
	}
}

func TestLoadConfigDefaultValues(t *testing.T) {
	// 필수 값만 설정
	os.Setenv("BINANCE_API_KEY", "test_key")
	os.Setenv("BINANCE_API_SECRET", "test_secret")
	
	defer func() {
		os.Unsetenv("BINANCE_API_KEY")
		os.Unsetenv("BINANCE_API_SECRET")
	}()
	
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	
	// 기본값 검증
	if cfg.Strategy.MarginType != "CROSSED" {
		t.Errorf("Expected default margin type 'CROSSED', got '%s'", cfg.Strategy.MarginType)
	}
	
	if cfg.Strategy.Leverage != 20 {
		t.Errorf("Expected default leverage 20, got %d", cfg.Strategy.Leverage)
	}
	
	if cfg.Strategy.MaxPositions != 5 {
		t.Errorf("Expected default max positions 5, got %d", cfg.Strategy.MaxPositions)
	}
	
	if cfg.Strategy.EntryMultiplier != 2.0 {
		t.Errorf("Expected default entry multiplier 2.0, got %.2f", cfg.Strategy.EntryMultiplier)
	}
	
	if cfg.Strategy.TakeProfitPct != 3.0 {
		t.Errorf("Expected default take profit 3.0%%, got %.2f%%", cfg.Strategy.TakeProfitPct)
	}
	
	if cfg.Strategy.StopLossPct != 3.5 {
		t.Errorf("Expected default stop loss 3.5%%, got %.2f%%", cfg.Strategy.StopLossPct)
	}
	
	if cfg.Strategy.ReverseEntryPct != 0.5 {
		t.Errorf("Expected default reverse entry 0.5%%, got %.2f%%", cfg.Strategy.ReverseEntryPct)
	}
	
	if cfg.Strategy.InvestmentAmount != 200.0 {
		t.Errorf("Expected default investment amount 200.0, got %.2f", cfg.Strategy.InvestmentAmount)
	}
}

func TestGetEnvOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "환경변수 존재",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "환경변수 없음",
			key:          "NONEXISTENT_KEY",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}
			
			result := getEnvOrDefault(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestGetEnvIntOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		expected     int
	}{
		{
			name:         "정상 정수",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "25",
			expected:     25,
		},
		{
			name:         "환경변수 없음",
			key:          "NONEXISTENT_INT",
			defaultValue: 10,
			envValue:     "",
			expected:     10,
		},
		{
			name:         "잘못된 형식",
			key:          "INVALID_INT",
			defaultValue: 10,
			envValue:     "abc",
			expected:     10,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}
			
			result := getEnvIntOrDefault(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestGetEnvFloatOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue float64
		envValue     string
		expected     float64
	}{
		{
			name:         "정상 실수",
			key:          "TEST_FLOAT",
			defaultValue: 10.5,
			envValue:     "25.75",
			expected:     25.75,
		},
		{
			name:         "환경변수 없음",
			key:          "NONEXISTENT_FLOAT",
			defaultValue: 10.5,
			envValue:     "",
			expected:     10.5,
		},
		{
			name:         "잘못된 형식",
			key:          "INVALID_FLOAT",
			defaultValue: 10.5,
			envValue:     "xyz",
			expected:     10.5,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}
			
			result := getEnvFloatOrDefault(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %.2f, got %.2f", tt.expected, result)
			}
		})
	}
}
