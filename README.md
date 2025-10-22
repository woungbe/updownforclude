# 바이낸스 선물 거래 봇

바이낸스 선물 거래를 위한 Go 기반 트레이딩 시스템입니다.

## 주요 기능

### 1. REST API
- ✅ 마켓 정보 조회 (최소/최대 주문 단위, 가격 단위 등)
- ✅ 레버리지 설정
- ✅ 시장가 주문 (Market Order)
- ✅ 스탑 마켓 주문 (Stop Market Order)
- ✅ TP/SL 주문 (Take Profit / Stop Loss)

### 2. User Data API
- ✅ 계정 잔고 조회 (USDT, 전체 자산)
- ✅ 포지션 조회 (열린 포지션, 손익 확인)
- ✅ 미체결 주문 조회 및 취소
- ✅ 레버리지 조회
- ✅ Listen Key 관리

### 3. WebSocket
- ✅ 실시간 가격 데이터 (Mark Price, 1초 업데이트)
- ✅ 실시간 체결 데이터 (Aggregated Trade)
- ✅ User Data Stream (계정/주문 실시간 업데이트)
- ✅ 자동 재연결 기능
- ✅ 다중 심볼 동시 구독 지원

## 설치 방법

### 1. 저장소 클론
```bash
git clone <your-repo-url>
cd updown-clude
```

### 2. 의존성 설치
```bash
go mod tidy
```

### 3. 환경 변수 설정
`.env.example` 파일을 복사하여 `.env` 파일을 생성하고 실제 API 키를 입력하세요.

```bash
cp .env.example .env
```

`.env` 파일 내용:
```env
BINANCE_API_KEY=your-actual-api-key
BINANCE_API_SECRET=your-actual-api-secret
BINANCE_TESTNET=true
DEFAULT_SYMBOL=BTCUSDT
DEFAULT_LEVERAGE=10
```

## 사용 방법

### 기본 실행 (WebSocket 예제)
```bash
go run main.go
```

### WebSocket 예제 실행
```bash
go run examples/websocket_example.go
```

## 코드 예제

### 1. REST API 사용 예제

```go
package main

import (
    "log"
    "woungbe.updateclaude/binance"
    "woungbe.updateclaude/config"
)

func main() {
    // 설정 로드
    cfg, _ := config.LoadConfig()
    
    // API 클라이언트 생성
    api := binance.NewBinanceFuturesAPI(
        cfg.BinanceAPIKey,
        cfg.BinanceAPISecret,
        cfg.BinanceTestnet,
    )
    
    // 마켓 정보 조회
    info, err := api.GetMarketInfo("BTCUSDT")
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Market Info: %+v", info)
    
    // 레버리지 설정
    err = api.SetLeverage("BTCUSDT", 10)
    if err != nil {
        log.Fatal(err)
    }
    
    // 시장가 매수 주문
    order, err := api.MarketOrder(binance.OrderParams{
        Symbol:   "BTCUSDT",
        Side:     "BUY",
        Quantity: 0.001,
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Order: %+v", order)
    
    // 스탑 로스 설정
    stopOrder, err := api.StopMarketOrder(binance.OrderParams{
        Symbol:     "BTCUSDT",
        Side:       "SELL",
        Quantity:   0.001,
        StopPrice:  30000.0,
        ReduceOnly: true,
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Stop Order: %+v", stopOrder)
    
    // TP 설정
    tpOrder, err := api.SetTPSL(binance.TPSLParams{
        Symbol:    "BTCUSDT",
        Side:      "SELL",
        StopPrice: 50000.0,
        Quantity:  0.001,
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("TP Order: %+v", tpOrder)
}
```

### 2. WebSocket 사용 예제

```go
package main

import (
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"
    "woungbe.updateclaude/websocket"
)

func main() {
    // WebSocket 클라이언트 생성 (testnet = true)
    ws := websocket.NewBinanceWebSocket(true)
    
    // 가격 데이터 핸들러
    ws.OnPrice(func(data websocket.PriceData) {
        fmt.Printf("Price: %s = %s\n", data.Symbol, data.Price)
    })
    
    // 체결 데이터 핸들러
    ws.OnTrade(func(data websocket.TradeData) {
        side := "BUY"
        if data.IsBuyerMaker {
            side = "SELL"
        }
        fmt.Printf("Trade: %s %s %s @ %s\n", 
            data.Symbol, side, data.Quantity, data.Price)
    })
    
    // 구독 시작
    symbols := []string{"BTCUSDT", "ETHUSDT"}
    err := ws.Subscribe(symbols, true, true) // price=true, trade=true
    if err != nil {
        log.Fatal(err)
    }
    
    // 종료 대기
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan
    
    ws.Close()
}
```

## 프로젝트 구조

```
updown-clude/
├── binance/          # REST API 클라이언트
│   └── api.go
├── websocket/        # WebSocket 클라이언트
│   └── websocket.go
├── config/           # 설정 관리
│   └── config.go
├── examples/         # 예제 코드
│   └── websocket_example.go
├── .env.example      # 환경 변수 템플릿
├── .gitignore
├── go.mod
├── main.go
└── README.md
```

## API 레퍼런스

### REST API

#### `NewBinanceFuturesAPI(apiKey, apiSecret string, testnet bool)`
API 클라이언트를 생성합니다.

#### `GetMarketInfo(symbol string) (*MarketInfo, error)`
심볼의 거래 정보를 조회합니다.
- 최소/최대 주문 수량
- 수량 단위 (stepSize)
- 최소 거래 금액 (minNotional)
- 가격/수량 정밀도

#### `SetLeverage(symbol string, leverage int) error`
레버리지를 설정합니다.

#### `MarketOrder(params OrderParams) (map[string]interface{}, error)`
시장가 주문을 실행합니다.

#### `StopMarketOrder(params OrderParams) (map[string]interface{}, error)`
스탑 마켓 주문을 실행합니다.

#### `SetTPSL(params TPSLParams) (map[string]interface{}, error)`
Take Profit / Stop Loss 주문을 설정합니다.

### WebSocket API

#### `NewBinanceWebSocket(testnet bool) *BinanceWebSocket`
WebSocket 클라이언트를 생성합니다.

#### `OnPrice(handler func(PriceData))`
가격 업데이트 핸들러를 등록합니다.

#### `OnTrade(handler func(TradeData))`
체결 데이터 핸들러를 등록합니다.

#### `Subscribe(symbols []string, price, trade bool) error`
심볼을 구독합니다.
- `symbols`: 구독할 심볼 리스트
- `price`: 가격 데이터 구독 여부
- `trade`: 체결 데이터 구독 여부

#### `Close()`
WebSocket 연결을 종료합니다.

#### `IsConnected() bool`
연결 상태를 확인합니다.

## 주의사항

1. **테스트넷 사용**: 처음에는 반드시 `BINANCE_TESTNET=true`로 설정하여 테스트넷에서 테스트하세요.
2. **API 키 보안**: `.env` 파일은 절대 Git에 커밋하지 마세요.
3. **자동 재연결**: WebSocket은 연결이 끊어지면 자동으로 재연결을 시도합니다.
4. **레이트 리밋**: 바이낸스 API 레이트 리밋을 주의하세요.

## 테스트넷 정보

- 테스트넷 URL: https://testnet.binancefuture.com
- 테스트넷에서 API 키 발급: https://testnet.binancefuture.com
- 테스트넷에서는 실제 자금이 사용되지 않습니다.

## 라이센스

MIT License

## 기여

Pull Request는 언제나 환영합니다!
