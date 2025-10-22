# PositionSide 설명

바이낸스 선물 거래에서는 두 가지 포지션 모드가 있습니다:

## 1. 단일 포지션 모드 (One-Way Mode) ❌ 이 프로젝트에서 사용 안 함
**PositionSide: "BOTH"**
- 한 번에 롱(LONG) 또는 숏(SHORT) 중 하나의 포지션만 보유 가능
- 가장 일반적이고 간단한 방식
- 반대 방향 주문 시 기존 포지션 청산

### 예시:
```
BUY (LONG 진입) → 롱 포지션 보유
SELL → 롱 포지션 청산 및 숏 진입 가능
```

## 2. 양방향 포지션 모드 (Hedge Mode) ✅ 이 프로젝트에서 사용
**PositionSide: "LONG" or "SHORT"**
- 동시에 롱과 숏 포지션을 분리하여 보유 가능
- 헷지(hedge) 전략에 사용
- 더 복잡한 거래 전략 가능

### 예시:
```
BUY + PositionSide=LONG → 롱 포지션
SELL + PositionSide=SHORT → 숏 포지션 (동시 보유 가능)
```

## 프로젝트 설정

⚠️ **이 프로젝트는 양방향 포지션 모드(Hedge Mode)만 지원합니다.**

모든 주문에 `positionSide: "LONG"` 또는 `positionSide: "SHORT"`를 **반드시** 명시해야 합니다:
- `MarketOrder`
- `StopMarketOrder`  
- `SetTPSL`

## 사용 방법

### LONG 포지션 진입
```go
result, err := api.MarketOrder(binance.OrderParams{
    Symbol:       "BTCUSDT",
    PositionSide: "LONG",  // 필수!
    Side:         "BUY",
    Quantity:     0.001,
})
```

### SHORT 포지션 진입
```go
result, err := api.MarketOrder(binance.OrderParams{
    Symbol:       "BTCUSDT",
    PositionSide: "SHORT",  // 필수!
    Side:         "SELL",
    Quantity:     0.001,
})
```

### LONG 포지션 청산
```go
result, err := api.MarketOrder(binance.OrderParams{
    Symbol:       "BTCUSDT",
    PositionSide: "LONG",   // LONG 포지션 청산
    Side:         "SELL",   // 매도로 청산
    Quantity:     0.001,
    ReduceOnly:   true,
})
```

### SHORT 포지션 청산
```go
result, err := api.MarketOrder(binance.OrderParams{
    Symbol:       "BTCUSDT",
    PositionSide: "SHORT",  // SHORT 포지션 청산
    Side:         "BUY",    // 매수로 청산
    Quantity:     0.001,
    ReduceOnly:   true,
})
```

## 주의사항

⚠️ **바이낸스 계정이 Hedge Mode로 설정되어 있어야 합니다!**

바이낸스에서 포지션 모드 확인/변경:
```
선물 거래 → 설정 → 포지션 모드 → "양방향 포지션 모드" 선택
```

⚠️ **PositionSide를 생략하거나 "BOTH"를 사용하면 에러가 발생합니다!**

```go
// ❌ 잘못된 예시 - 에러 발생
api.MarketOrder(binance.OrderParams{
    Symbol:   "BTCUSDT",
    Side:     "BUY",
    Quantity: 0.001,
    // PositionSide 생략 - 에러!
})

// ❌ 잘못된 예시 - 에러 발생  
api.MarketOrder(binance.OrderParams{
    Symbol:       "BTCUSDT",
    PositionSide: "BOTH",  // One-Way Mode 값 - 에러!
    Side:         "BUY",
    Quantity:     0.001,
})

// ✅ 올바른 예시
api.MarketOrder(binance.OrderParams{
    Symbol:       "BTCUSDT",
    PositionSide: "LONG",  // 명시적으로 LONG 또는 SHORT 사용
    Side:         "BUY",
    Quantity:     0.001,
})
```

## 변경 사항 (2025-10-22)

- **제거됨**: `PositionSide: "BOTH"` 지원 제거
- **필수 사항**: 모든 주문에 `PositionSide: "LONG"` 또는 `"SHORT"` 명시 필요
- **검증 추가**: 잘못된 PositionSide 값 사용 시 에러 반환
