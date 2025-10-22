package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	BinanceAPIKey    string
	BinanceAPISecret string
	BinanceTestnet   bool
	DefaultSymbol    string
	DefaultLeverage  int
	
	// 트레이딩 전략 설정
	Strategy StrategyConfig
}

type StrategyConfig struct {
	MarginType       string  // "CROSSED" (교차) 또는 "ISOLATED" (격리)
	Symbol           string  // 거래 심볼 (예: BTCUSDT)
	Leverage         int     // 레버리지 (기본: 20)
	MaxPositions     int     // 최대 포지션 횟수 (기본: 5)
	EntryMultiplier  float64 // 진입 배율 (기본: 2)
	TakeProfitPct    float64 // 익절 간격 % (기본: 3.0)
	StopLossPct      float64 // 손절 간격 % (기본: 3.5)
	ReverseEntryPct  float64 // 반대 매매 간격 % (기본: 0.5)
	InvestmentAmount float64 // 투입 금액 USDT (기본: 200)
}

// LoadConfig .env 파일에서 설정을 로드합니다
func LoadConfig() (*Config, error) {
	// .env 파일 로드 (파일이 없어도 에러를 발생시키지 않음)
	// 여러 경로에서 .env 파일 찾기 시도
	envPaths := []string{
		".env",           // 현재 디렉토리
		"../.env",        // 상위 디렉토리 
		"../../.env",     // 상위의 상위 디렉토리
	}

	for _, path := range envPaths {
		if err := godotenv.Load(path); err == nil {
			break // 성공적으로 로드되면 중단
		}
	}

	config := &Config{
		BinanceAPIKey:    os.Getenv("BINANCE_API_KEY"),
		BinanceAPISecret: os.Getenv("BINANCE_API_SECRET"),
		DefaultSymbol:    getEnvOrDefault("DEFAULT_SYMBOL", "XRPUSDT"),
	}

	// 테스트넷 설정
	testnet := getEnvOrDefault("BINANCE_TESTNET", "false")
	config.BinanceTestnet = testnet == "true"

	// 레버리지 설정
	leverage := getEnvOrDefault("DEFAULT_LEVERAGE", "20")
	leverageInt, err := strconv.Atoi(leverage)
	if err != nil {
		return nil, fmt.Errorf("invalid DEFAULT_LEVERAGE value: %s", leverage)
	}
	config.DefaultLeverage = leverageInt

	// 트레이딩 전략 설정 로드
	config.Strategy = loadStrategyConfig()

	// API 키 검증
	if config.BinanceAPIKey == "" {
		return nil, fmt.Errorf("BINANCE_API_KEY is required")
	}
	if config.BinanceAPISecret == "" {
		return nil, fmt.Errorf("BINANCE_API_SECRET is required")
	}

	return config, nil
}

// loadStrategyConfig 트레이딩 전략 설정을 로드합니다
func loadStrategyConfig() StrategyConfig {
	marginType := getEnvOrDefault("MARGIN_TYPE", "CROSSED")
	if marginType != "CROSSED" && marginType != "ISOLATED" {
		marginType = "CROSSED"
	}

	symbol := getEnvOrDefault("STRATEGY_SYMBOL", "BTCUSDT")
	leverage := getEnvIntOrDefault("STRATEGY_LEVERAGE", 20)
	maxPositions := getEnvIntOrDefault("MAX_POSITIONS", 5)
	entryMultiplier := getEnvFloatOrDefault("ENTRY_MULTIPLIER", 2.0)
	takeProfitPct := getEnvFloatOrDefault("TAKE_PROFIT_PCT", 3.0)
	stopLossPct := getEnvFloatOrDefault("STOP_LOSS_PCT", 3.5)
	reverseEntryPct := getEnvFloatOrDefault("REVERSE_ENTRY_PCT", 0.5)
	investmentAmount := getEnvFloatOrDefault("INVESTMENT_AMOUNT", 200.0)

	return StrategyConfig{
		MarginType:       marginType,
		Symbol:           symbol,
		Leverage:         leverage,
		MaxPositions:     maxPositions,
		EntryMultiplier:  entryMultiplier,
		TakeProfitPct:    takeProfitPct,
		StopLossPct:      stopLossPct,
		ReverseEntryPct:  reverseEntryPct,
		InvestmentAmount: investmentAmount,
	}
}

// getEnvOrDefault 환경변수를 가져오거나 기본값을 반환합니다
func getEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvIntOrDefault 정수형 환경변수를 가져오거나 기본값을 반환합니다
func getEnvIntOrDefault(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

// getEnvFloatOrDefault 실수형 환경변수를 가져오거나 기본값을 반환합니다
func getEnvFloatOrDefault(key string, defaultValue float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	floatValue, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return defaultValue
	}
	return floatValue
}

// PrintStrategy 전략 설정을 출력합니다
func (c *Config) PrintStrategy() {
	fmt.Println("=== Trading Strategy Configuration ===")
	fmt.Printf("Margin Type: %s\n", c.Strategy.MarginType)
	fmt.Printf("Symbol: %s\n", c.Strategy.Symbol)
	fmt.Printf("Leverage: %dx\n", c.Strategy.Leverage)
	fmt.Printf("Max Positions: %d\n", c.Strategy.MaxPositions)
	fmt.Printf("Entry Multiplier: %.1fx\n", c.Strategy.EntryMultiplier)
	fmt.Printf("Take Profit: %.2f%%\n", c.Strategy.TakeProfitPct)
	fmt.Printf("Stop Loss: %.2f%%\n", c.Strategy.StopLossPct)
	fmt.Printf("Reverse Entry: %.2f%%\n", c.Strategy.ReverseEntryPct)
	fmt.Printf("Investment Amount: %.2f USDT\n", c.Strategy.InvestmentAmount)
	fmt.Println("=====================================")
}
