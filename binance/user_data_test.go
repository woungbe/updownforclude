package binance

import (
	"fmt"
	"testing"

	"woungbe.updateclaude/config"
)

// User Data 구조체 검증 테스트

func TestGetListenKey(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	listenKey, err := api.GetListenKey()
	if err != nil {
		t.Fatalf("GetListenKey failed: %v", err)
	}
	fmt.Println("ListenKey:", listenKey)
}

func TestKeepAliveListenKey(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	err = api.KeepAliveListenKey()
	if err != nil {
		t.Fatalf("KeepAliveListenKey failed: %v", err)
	}
	fmt.Println("KeepAliveListenKey success")
}

func TestCloseListenKey(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	err = api.CloseListenKey()
	if err != nil {
		t.Fatalf("CloseListenKey failed: %v", err)
	}
	fmt.Println("CloseListenKey success")
}

func TestGetBalance(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	balances, err := api.GetBalance()
	if err != nil {
		t.Fatalf("GetBalance failed: %v", err)
	}
	fmt.Println("Balance:", balances)
}

func TestGetUSDTBalance(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	usdtBalance, err := api.GetUSDTBalance()
	if err != nil {
		t.Fatalf("GetUSDTBalance failed: %v", err)
	}
	fmt.Println("USDT Balance:", usdtBalance)
}

func TestGetPositions(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	positions, err := api.GetPositions()
	if err != nil {
		t.Fatalf("GetPositions failed: %v", err)
	}
	fmt.Println("Positions:", positions)
}

func TestGetPosition(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	positions, err := api.GetPosition("XRPUSDT")
	if err != nil {
		t.Fatalf("GetPositions failed: %v", err)
	}
	fmt.Println("Positions:", positions)
}

func TestGetOpenOrders(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	openOrders, err := api.GetOpenOrders("XRPUSDT")
	if err != nil {
		t.Fatalf("GetOpenOrders failed: %v", err)
	}
	fmt.Println("OpenOrders:", openOrders)
}	

func TestGetAllOpenOrders(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	allOpenOrders, err := api.GetAllOpenOrders()
	if err != nil {
		t.Fatalf("GetAllOpenOrders failed: %v", err)
	}
	fmt.Println("AllOpenOrders:", allOpenOrders)
}

func TestGetSymbolLeverage(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	symbolLeverage, err := api.GetSymbolLeverage("XRPUSDT")
	if err != nil {
		t.Fatalf("GetSymbolLeverage failed: %v", err)
	}
	fmt.Println("SymbolLeverage:", symbolLeverage)
}

func TestGetAccountInfo(t *testing.T) {
	config, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	api := NewBinanceFuturesAPI(config.BinanceAPIKey, config.BinanceAPISecret, config.BinanceTestnet)
	accountInfo, err := api.GetAccountInfo()
	if err != nil {
		t.Fatalf("GetAccountInfo failed: %v", err)
	}
	fmt.Println("AccountInfo:", accountInfo)
}


// 미체결 주문하기 테스트 


