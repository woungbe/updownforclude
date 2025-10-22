# User Data 실제 API 테스트 가이드

실제 바이낸스 테스트넷 API를 사용하여 유저 데이터 기능을 테스트하는 방법입니다.

## 🚀 빠른 시작

### 1. 환경변수 설정

```bash
# Windows (PowerShell)
$env:BINANCE_TESTNET_API_KEY="your-testnet-api-key"
$env:BINANCE_TESTNET_API_SECRET="your-testnet-api-secret"

# Windows (CMD)
set BINANCE_TESTNET_API_KEY=your-testnet-api-key
set BINANCE_TESTNET_API_SECRET=your-testnet-api-secret

# Linux/Mac
export BINANCE_TESTNET_API_KEY="your-testnet-api-key"
export BINANCE_TESTNET_API_SECRET="your-testnet-api-secret"
```

### 2. 테스트 실행

```bash
# 전체 유저 데이터 테스트 실행
go test -tags=real ./binance -v -run TestRealUserData

# 특정 테스트만 실행
go test -tags=real ./binance -v -run TestRealGetBalance
go test -tags=real ./binance -v -run TestRealGetPositions
go test -tags=real ./binance -v -run TestRealGetOpenOrders
```

## 📋 테스트 목록

### 1. Listen Key 관리
```bash
# Listen Key 생성
go test -tags=real ./binance -v -run TestRealGetListenKey

# Listen Key 연장
go test -tags=real ./binance -v -run TestRealKeepAliveListenKey
```

### 2. 잔고 조회
```bash
# 전체 잔고
go test -tags=real ./binance -v -run TestRealGetBalance

# USDT 잔고만
go test -tags=real ./binance -v -run TestRealGetUSDTBalance
```

### 3. 포지션 조회
```bash
# 전체 포지션
go test -tags=real ./binance -v -run TestRealGetPositions

# 특정 심볼 포지션
go test -tags=real ./binance -v -run TestRealGetPosition

# 포지션 존재 여부
go test -tags=real ./binance -v -run TestRealHasOpenPosition

# 포지션 요약
go test -tags=real ./binance -v -run TestRealGetPositionSummary
```

### 4. 미체결 주문 조회
```bash
# 특정 심볼 미체결 주문
go test -tags=real ./binance -v -run TestRealGetOpenOrders

# 전체 미체결 주문
go test -tags=real ./binance -v -run TestRealGetAllOpenOrders
```

### 5. 레버리지 조회
```bash
go test -tags=real ./binance -v -run TestRealGetSymbolLeverage
```

### 6. 계정 정보
```bash
go test -tags=real ./binance -v -run TestRealGetAccountInfo
```

### 7. 전체 플로우
```bash
# 모든 기능을 순차적으로 테스트
go test -tags=real ./binance -v -run TestRealCompleteUserDataFlow
```

## 📊 예상 출력

```bash
=== RUN   TestRealGetBalance
    user_data_real_test.go:86: 💰 잔고 조회 테스트
    user_data_real_test.go:95: ✅ 잔고 조회 성공: 2개 자산
    user_data_real_test.go:102:    💵 USDT Balance: 1000.50
    user_data_real_test.go:103:    💵 Available: 950.25
    user_data_real_test.go:104:    📊 Unrealized PnL: 50.25
--- PASS: TestRealGetBalance (0.45s)

=== RUN   TestRealGetPositions
    user_data_real_test.go:134: 📈 포지션 조회 테스트
    user_data_real_test.go:141: ✅ 포지션 조회 성공: 125개 심볼
    user_data_real_test.go:152:    📍 BTCUSDT [LONG] 20x
    user_data_real_test.go:153:       Amount: 0.00100000
    user_data_real_test.go:154:       Entry: 50000.0000 | Mark: 51000.0000
    user_data_real_test.go:155:       PnL: 1.00 USDT
    user_data_real_test.go:156:       Margin Type: cross
    user_data_real_test.go:164:    ✅ 열린 포지션: 1개
--- PASS: TestRealGetPositions (0.52s)

=== RUN   TestRealCompleteUserDataFlow
    user_data_real_test.go:380: 🎬 전체 유저 데이터 플로우 테스트
    user_data_real_test.go:381: ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
    user_data_real_test.go:384: 
    user_data_real_test.go:384: 1️⃣  STEP 1: 잔고 조회
    user_data_real_test.go:389: ✅ USDT: 1000.00 (Available: 950.00)
    user_data_real_test.go:395: 
    user_data_real_test.go:395: 2️⃣  STEP 2: 포지션 조회
    user_data_real_test.go:406: ✅ 전체: 125개, 열린 포지션: 1개
    user_data_real_test.go:411: 
    user_data_real_test.go:411: 3️⃣  STEP 3: 미체결 주문 조회
    user_data_real_test.go:416: ✅ 미체결 주문: 2개
    user_data_real_test.go:421: 
    user_data_real_test.go:421: 4️⃣  STEP 4: 레버리지 조회
    user_data_real_test.go:426: ✅ BTCUSDT: 20x
    user_data_real_test.go:431: 
    user_data_real_test.go:431: 5️⃣  STEP 5: Listen Key 생성
    user_data_real_test.go:436: ✅ Listen Key: pqKp5HjYLEXXXXXXXXXX...
    user_data_real_test.go:444: 
    user_data_real_test.go:444: ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
    user_data_real_test.go:445: 🎉 전체 유저 데이터 플로우 테스트 완료!
--- PASS: TestRealCompleteUserDataFlow (6.12s)

PASS
ok      woungbe.updateclaude/binance    8.234s
```

## 🎯 각 테스트 설명

### TestRealGetListenKey
- Listen Key 생성 기능 테스트
- 생성된 키의 길이 검증
- 자동으로 키 정리

### TestRealGetBalance
- 계정의 전체 자산 조회
- USDT 잔고 확인
- 사용 가능 잔고 및 미실현 손익 표시

### TestRealGetPositions
- 모든 심볼의 포지션 조회
- 열린 포지션만 필터링하여 표시
- 포지션별 상세 정보 출력

### TestRealGetOpenOrders
- 특정 심볼의 미체결 주문 조회
- 주문 타입, 가격, 수량 등 상세 정보
- Stop 주문의 경우 스탑 가격도 표시

### TestRealCompleteUserDataFlow
- 위의 모든 기능을 순차적으로 테스트
- 실제 트레이딩 봇의 초기화 과정을 시뮬레이션
- 각 단계별 1초 딜레이

## ⚠️ 주의사항

### 1. 테스트넷 전용
- **반드시 테스트넷 API 키만 사용하세요**
- 실제 API 키를 사용하면 안 됩니다
- 테스트넷에서는 실제 자금이 사용되지 않습니다

### 2. 환경변수 필수
- 환경변수가 설정되지 않으면 테스트가 자동으로 스킵됩니다
- 테스트 실행 전 환경변수 설정 확인 필요

### 3. API 제한
- 연속적인 테스트 실행 시 API 레이트 리밋 주의
- 각 테스트 사이에 자동으로 딜레이가 추가됨

### 4. 데이터 의존성
- 일부 테스트는 계정에 포지션이나 주문이 있어야 정상 동작
- 포지션이 없는 경우 정상적으로 스킵됨

## 🔧 문제 해결

### "환경변수 미설정" 오류
```bash
# 환경변수가 제대로 설정되었는지 확인
echo $BINANCE_TESTNET_API_KEY  # Linux/Mac
echo %BINANCE_TESTNET_API_KEY%  # Windows CMD
$env:BINANCE_TESTNET_API_KEY    # Windows PowerShell
```

### API 호출 실패
```bash
# 1. API 키가 유효한지 확인
# 2. 테스트넷 웹사이트에서 키 상태 확인
# 3. 네트워크 연결 확인
# 4. 방화벽 설정 확인
```

### 타임아웃 오류
```bash
# 타임아웃 시간을 늘려서 실행
go test -tags=real ./binance -v -timeout 30s -run TestReal
```

## 📝 테스트 확장

새로운 테스트 추가 방법:

```go
// +build real

func TestRealMyNewFeature(t *testing.T) {
    api := getRealTestAPI(t)
    
    t.Log("🧪 새로운 기능 테스트")
    
    // 테스트 코드 작성
    result, err := api.MyNewFunction()
    if err != nil {
        t.Fatalf("❌ 실패: %v", err)
    }
    
    t.Logf("✅ 성공: %v", result)
}
```

## 🔗 관련 문서

- [User Data API 가이드](USER_DATA_API.md)
- [바이낸스 테스트넷](https://testnet.binancefuture.com/)
- [바이낸스 API 문서](https://binance-docs.github.io/apidocs/futures/en/)

## 📊 빠른 실행 스크립트

Windows용 배치 파일을 만들어서 사용할 수도 있습니다:

```batch
@echo off
echo ========================================
echo Binance User Data Real API Tests
echo ========================================
echo.

REM 환경변수 확인
if "%BINANCE_TESTNET_API_KEY%"=="" (
    echo [ERROR] BINANCE_TESTNET_API_KEY not set!
    pause
    exit /b 1
)

echo Running User Data tests...
echo.

go test -tags=real ./binance -v -run TestRealUserData -timeout 30s

echo.
echo ========================================
echo Tests completed!
echo ========================================
pause
```

이 파일을 `run_user_data_tests.bat`로 저장하고 실행하면 됩니다.
