# User Data API 가이드

바이낸스 선물 계정의 데이터를 조회하고 실시간으로 모니터링하는 기능입니다.

## 📋 목차

1. [잔고 조회](#잔고-조회)
2. [포지션 조회](#포지션-조회)
3. [미체결 주문 조회](#미체결-주문-조회)
4. [레버리지 조회](#레버리지-조회)
5. [Listen Key 관리](#listen-key-관리)
6. [User Data Stream](#user-data-stream)

## 💰 잔고 조회

### 전체 잔고 조회

```go
balances, err := api.GetBalance()
if err != nil {
    log.Fatal(err)
}

for _, balance := range balances {
    fmt.Printf("%s: %.2f (Available: %.2f)\n", 
        balance.Asset, 
        balance.Balance, 
        balance.AvailableBalance)
}
```

### USDT 잔고만 조회

```go
usdtBalance, err := api.GetUSDTBalance()
if err != nil {
    log.Fatal(err)
}

fmt.Printf("USDT Balance: %.2f\n", usdtBalance.Balance)
fmt.Printf("Available: %.2f\n", usdtBalance.AvailableBalance)
fmt.Printf("Unrealized PnL: %.2f\n", usdtBalance.CrossUnPnl)
```

## 📈 포지션 조회

### 모든 포지션 조회

```go
positions, err := api.GetPositions()
if err != nil {
    log.Fatal(err)
}

for _, pos := range positions {
    if pos.PositionAmt != 0 {
        fmt.Printf("%s: %.8f @ %.2f\n", 
            pos.Symbol, 
            pos.PositionAmt, 
            pos.EntryPrice)
    }
}
```

### 특정 심볼 포지션 조회

```go
position, err := api.GetPosition("BTCUSDT")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Position Amount: %.8f\n", position.PositionAmt)
fmt.Printf("Entry Price: %.2f\n", position.EntryPrice)
fmt.Printf("Mark Price: %.2f\n", position.MarkPrice)
fmt.Printf("Unrealized PnL: %.2f USDT\n", position.UnRealizedProfit)
fmt.Printf("Leverage: %dx\n", position.Leverage)
```

### 포지션 존재 여부 확인

```go
hasPosition, err := api.HasOpenPosition("BTCUSDT")
if err != nil {
    log.Fatal(err)
}

if hasPosition {
    fmt.Println("포지션 있음")
} else {
    fmt.Println("포지션 없음")
}
```

### 포지션 요약 정보

```go
summary, err := api.GetPositionSummary("BTCUSDT")
if err != nil {
    log.Fatal(err)
}

fmt.Println(summary)
// 출력 예: Symbol: BTCUSDT | Side: LONG | Amount: 0.00100000 | Entry: 50000.00 | Mark: 51000.00 | PnL: 1.00 USDT (2.00%) | Leverage: 20x
```

## 📋 미체결 주문 조회

### 특정 심볼의 미체결 주문

```go
orders, err := api.GetOpenOrders("BTCUSDT")
if err != nil {
    log.Fatal(err)
}

for _, order := range orders {
    fmt.Printf("Order #%d: %s %s @ %.2f\n", 
        order.OrderId, 
        order.Side, 
        order.Type, 
        order.Price)
}
```

### 전체 미체결 주문

```go
allOrders, err := api.GetAllOpenOrders()
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Total open orders: %d\n", len(allOrders))
```

### 주문 취소

```go
// 특정 주문 취소
err := api.CancelOrder("BTCUSDT", 123456789)
if err != nil {
    log.Fatal(err)
}

// 심볼의 모든 주문 취소
err = api.CancelAllOpenOrders("BTCUSDT")
if err != nil {
    log.Fatal(err)
}
```

## ⚙️ 레버리지 조회

```go
leverage, err := api.GetSymbolLeverage("BTCUSDT")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("%s: %dx\n", leverage.Symbol, leverage.Leverage)
```

## 🔑 Listen Key 관리

Listen Key는 User Data Stream을 사용하기 위해 필요합니다.

### Listen Key 생성

```go
listenKey, err := api.GetListenKey()
if err != nil {
    log.Fatal(err)
}

fmt.Println("Listen Key:", listenKey)
```

### Listen Key 연장

Listen Key는 60분 후 만료되므로, 30분마다 연장해야 합니다.

```go
err := api.KeepAliveListenKey()
if err != nil {
    log.Fatal(err)
}
```

### Listen Key 종료

```go
err := api.CloseListenKey()
if err != nil {
    log.Fatal(err)
}
```

## 🔔 User Data Stream

실시간으로 계정 업데이트를 받을 수 있는 WebSocket 연결입니다.

### 기본 사용법

```go
// 1. Listen Key 생성
listenKey, err := api.GetListenKey()
if err != nil {
    log.Fatal(err)
}

// 2. User Data WebSocket 생성
userDataWS := websocket.NewUserDataWebSocket(testnet, listenKey)

// 3. 계정 업데이트 핸들러 등록
userDataWS.OnAccountUpdate(func(update websocket.AccountUpdate) {
    fmt.Println("계정 업데이트 수신")
    
    // 잔고 변경
    for _, balance := range update.Balances {
        fmt.Printf("  %s: %s\n", balance.Asset, balance.WalletBalance)
    }
    
    // 포지션 변경
    for _, pos := range update.Positions {
        fmt.Printf("  %s: %s @ %s\n", 
            pos.Symbol, pos.PositionAmt, pos.EntryPrice)
    }
})

// 4. 주문 업데이트 핸들러 등록
userDataWS.OnOrderUpdate(func(update websocket.OrderUpdate) {
    fmt.Printf("주문 업데이트: %s %s %s\n", 
        update.Symbol, update.Side, update.OrderStatus)
    
    if update.OrderStatus == "FILLED" {
        fmt.Printf("  체결가: %s\n", update.AvgPrice)
    }
})

// 5. 연결
if err := userDataWS.Connect(); err != nil {
    log.Fatal(err)
}

// 6. Listen Key 자동 연장 (30분마다)
go func() {
    ticker := time.NewTicker(30 * time.Minute)
    defer ticker.Stop()
    
    for range ticker.C {
        api.KeepAliveListenKey()
    }
}()

// 7. 종료 시 정리
defer func() {
    userDataWS.Close()
    api.CloseListenKey()
}()
```

### 이벤트 타입

#### 계정 업데이트 (ACCOUNT_UPDATE)

계정 잔고나 포지션이 변경되면 발생합니다.

```go
type AccountUpdate struct {
    EventType string
    EventTime int64
    Balances  []struct {
        Asset              string
        WalletBalance      string
        CrossWalletBalance string
        BalanceChange      string
    }
    Positions []struct {
        Symbol        string
        PositionAmt   string
        EntryPrice    string
        UnrealizedPnL string
        MarginType    string
        PositionSide  string
    }
}
```

#### 주문 업데이트 (ORDER_TRADE_UPDATE)

주문이 생성, 체결, 취소되면 발생합니다.

```go
type OrderUpdate struct {
    EventType       string
    EventTime       int64
    Symbol          string
    Side            string  // BUY, SELL
    OrderType       string  // LIMIT, MARKET, STOP_MARKET, etc
    OrderStatus     string  // NEW, FILLED, CANCELED, etc
    ExecutionType   string  // NEW, TRADE, CANCELED, etc
    OrderId         int64
    Price           string
    AvgPrice        string
    OrigQty         string
    ExecutedQty     string
    RealizedProfit  string
    PositionSide    string
}
```

### 주문 상태

| Status | 설명 |
|--------|------|
| NEW | 주문이 생성됨 |
| PARTIALLY_FILLED | 부분 체결 |
| FILLED | 완전 체결 |
| CANCELED | 취소됨 |
| REJECTED | 거부됨 |
| EXPIRED | 만료됨 |

### 실행 타입

| ExecutionType | 설명 |
|---------------|------|
| NEW | 새 주문 |
| TRADE | 체결 발생 |
| CANCELED | 주문 취소 |
| CALCULATED | 청산 |
| EXPIRED | 만료 |

## 📊 계정 정보 통합 조회

모든 계정 정보를 한 번에 조회합니다.

```go
accountInfo, err := api.GetAccountInfo()
if err != nil {
    log.Fatal(err)
}

// 전체 정보가 map으로 반환됨
fmt.Printf("Total Wallet Balance: %v\n", accountInfo["totalWalletBalance"])
fmt.Printf("Total Unrealized Profit: %v\n", accountInfo["totalUnrealizedProfit"])
```

## 🎯 실전 예제

### 1. 포지션 모니터링

```go
func monitorPosition(api *binance.BinanceFuturesAPI, symbol string) {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        position, err := api.GetPosition(symbol)
        if err != nil {
            continue
        }
        
        if position.PositionAmt != 0 {
            summary, _ := api.GetPositionSummary(symbol)
            fmt.Println(summary)
        }
    }
}
```

### 2. 미체결 주문 관리

```go
func cleanupOldOrders(api *binance.BinanceFuturesAPI, symbol string) {
    orders, err := api.GetOpenOrders(symbol)
    if err != nil {
        return
    }
    
    now := time.Now().Unix() * 1000
    
    for _, order := range orders {
        // 1시간 이상 된 주문 취소
        if now - order.Time > 3600000 {
            api.CancelOrder(symbol, order.OrderId)
            fmt.Printf("Canceled old order: %d\n", order.OrderId)
        }
    }
}
```

### 3. 실시간 손익 모니터링

```go
func monitorPnL(api *binance.BinanceFuturesAPI) {
    listenKey, _ := api.GetListenKey()
    ws := websocket.NewUserDataWebSocket(testnet, listenKey)
    
    ws.OnAccountUpdate(func(update websocket.AccountUpdate) {
        for _, pos := range update.Positions {
            if pos.PositionAmt != "0" {
                fmt.Printf("📊 %s PnL: %s USDT\n", 
                    pos.Symbol, pos.UnrealizedPnL)
            }
        }
    })
    
    ws.Connect()
}
```

## ⚠️ 주의사항

### Listen Key 관리
- Listen Key는 60분 후 자동 만료됩니다
- 30분마다 `KeepAliveListenKey()` 호출 필요
- 프로그램 종료 시 `CloseListenKey()` 호출 권장

### API 호출 제한
- 계정 정보 조회: 초당 5회
- Listen Key 생성: 분당 5회
- 주문 조회: 초당 20회

### 에러 처리
```go
// 포지션이 없을 때
position, err := api.GetPosition("BTCUSDT")
if err != nil {
    if err.Error() == "no open position found for symbol: BTCUSDT" {
        // 포지션 없음 - 정상
    } else {
        // 실제 에러
        log.Fatal(err)
    }
}
```

## 📝 전체 예제

`examples/user_data_example.go` 파일을 참조하세요.

```bash
go run examples/user_data_example.go
```

## 🔗 관련 문서

- [Binance Futures API 문서](https://binance-docs.github.io/apidocs/futures/en/)
- [User Data Stream 문서](https://binance-docs.github.io/apidocs/futures/en/#user-data-streams)
- [WebSocket Stream 문서](https://binance-docs.github.io/apidocs/futures/en/#websocket-market-streams)

## 🧪 테스트

```bash
# User Data API 테스트
go test ./binance -v -run TestGet

# 실제 API 테스트 (테스트넷)
go test -tags=real ./binance -v -run TestRealUserData
```
