# 테스트 가이드

이 문서는 updown-clude 프로젝트의 테스트 실행 방법을 설명합니다.

## 테스트 파일 구조

```
updown-clude/
├── config/
│   ├── config.go
│   └── config_test.go          # Config 테스트
├── service/
│   ├── trading.go
│   ├── trading_test.go         # Trading Service 테스트
│   └── test_helpers.go         # 테스트 헬퍼
├── websocket/
│   ├── websocket.go
│   └── websocket_test.go       # WebSocket 테스트
└── binance/
    ├── api.go
    └── api_test.go             # API 테스트
```

## 테스트 실행 방법

### 전체 테스트 실행
```bash
cd C:\Project\private\updown-clude
go test ./...
```

### 패키지별 테스트 실행

#### Config 테스트
```bash
go test ./config -v
```

#### Service 테스트
```bash
go test ./service -v
```

#### WebSocket 테스트
```bash
go test ./websocket -v
```

#### Binance API 테스트
```bash
go test ./binance -v
```

### 특정 테스트 함수만 실행
```bash
# Config의 특정 테스트만 실행
go test ./config -v -run TestLoadConfig

# Service의 특정 테스트만 실행
go test ./service -v -run TestCalculateEntryMargins
```

### 커버리지 확인
```bash
# 전체 커버리지
go test ./... -cover

# 커버리지 상세 보기
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### 벤치마크 실행
```bash
go test ./... -bench=.
```

## 테스트 케이스 설명

### 1. Config 테스트 (`config_test.go`)

#### TestLoadConfig
- 환경변수를 통한 설정 로드 테스트
- 모든 설정값이 올바르게 파싱되는지 검증

#### TestLoadConfigMissingAPIKey
- 필수 값(API 키) 누락 시 에러 처리 테스트

#### TestLoadConfigDefaultValues
- 기본값이 올바르게 적용되는지 테스트
- CROSSED, 레버리지 20배, 5회차, 2배 배율 등

#### TestGetEnvOrDefault
- 환경변수 헬퍼 함수 테스트
- 값 존재/부재 시나리오

#### TestGetEnvIntOrDefault / TestGetEnvFloatOrDefault
- 정수/실수 환경변수 파싱 테스트
- 잘못된 형식 처리 검증

### 2. Service 테스트 (`trading_test.go`)

#### TestCalculateEntryMargins
- 회차별 마진 금액 계산 테스트
- 다양한 투자금액, 회차, 배율 조합 검증
- 총합이 투자 금액과 일치하는지 확인

**테스트 케이스:**
- 200 USDT, 5회차, 2배 → 1회차 6.45 USDT
- 300 USDT, 3회차, 3배 → 1회차 23.08 USDT
- 100 USDT, 4회차, 2배 → 1회차 6.67 USDT

#### TestRoundQuantity
- 수량 반올림 기능 테스트
- StepSize에 맞는 정확한 반올림 검증

**테스트 케이스:**
- 0.001 stepSize
- 0.0001 stepSize
- 0.01 stepSize
- 1 stepSize

#### TestTPSLPriceCalculation
- 익절/손절 가격 계산 테스트
- 롱/숏 포지션별 정확한 가격 계산 검증

**예시:**
- 롱 50,000 USDT, TP 3% → 51,500 USDT
- 숏 50,000 USDT, SL 3.5% → 51,750 USDT

#### TestReverseEntryPriceCalculation
- 반대 매매 진입가 계산 테스트
- 롱→숏, 숏→롱 전환 시 정확한 가격

#### TestMarginAndLeverageCalculation
- 마진 × 레버리지 = 주문금액 계산 테스트
- 다양한 레버리지와 가격 조합 검증

#### TestPnLCalculation
- 손익 계산 테스트
- 롱/숏, 수익/손실 모든 경우의 수 검증

**예시:**
- 롱 50,000→51,000 USDT, 마진 10, 레버 20배 → PnL +4 USDT (+40%)
- 숏 50,000→51,000 USDT, 마진 10, 레버 20배 → PnL -4 USDT (-40%)

### 3. WebSocket 테스트 (`websocket_test.go`)

#### TestPriceDataStructure / TestTradeDataStructure
- 데이터 구조체 필드 검증

#### TestNewBinanceWebSocket
- WebSocket 클라이언트 생성 테스트
- 메인넷/테스트넷 URL 검증

#### TestWebSocketHandlerRegistration
- 핸들러 등록 및 다중 핸들러 관리 테스트

#### TestHandlePriceData / TestHandleTradeData
- 가격/체결 데이터 처리 로직 테스트
- 핸들러 호출 검증

#### TestIsConnected
- 연결 상태 관리 테스트

### 4. Binance API 테스트 (`api_test.go`)

#### TestNewBinanceFuturesAPI
- API 클라이언트 생성 테스트
- 메인넷/테스트넷 URL 설정 검증

#### TestSignature
- HMAC SHA256 서명 생성 테스트
- 서명 길이 및 형식 검증

#### TestOrderParamsValidation
- 주문 파라미터 구조체 검증

#### TestTPSLParamsValidation
- TP/SL 파라미터 구조체 검증

#### TestMarketInfoStructure
- 마켓 정보 구조체 검증

## 테스트 작성 가이드

### 새로운 테스트 추가하기

1. **테스트 파일 생성**
   ```bash
   # 파일명은 반드시 _test.go로 끝나야 함
   touch my_module_test.go
   ```

2. **테스트 함수 작성**
   ```go
   func TestMyFunction(t *testing.T) {
       // Arrange (준비)
       input := "test"
       expected := "result"
       
       // Act (실행)
       result := MyFunction(input)
       
       // Assert (검증)
       if result != expected {
           t.Errorf("Expected %s, got %s", expected, result)
       }
   }
   ```

3. **테이블 기반 테스트**
   ```go
   func TestMyFunction(t *testing.T) {
       tests := []struct {
           name     string
           input    string
           expected string
       }{
           {"케이스1", "input1", "output1"},
           {"케이스2", "input2", "output2"},
       }
       
       for _, tt := range tests {
           t.Run(tt.name, func(t *testing.T) {
               result := MyFunction(tt.input)
               if result != tt.expected {
                   t.Errorf("Expected %s, got %s", tt.expected, result)
               }
           })
       }
   }
   ```

## 주의사항

### 환경변수 정리
테스트에서 환경변수를 설정한 경우, 반드시 `defer`로 정리해야 합니다:

```go
os.Setenv("TEST_VAR", "value")
defer os.Unsetenv("TEST_VAR")
```

### 실제 API 호출 방지
단위 테스트에서는 실제 바이낸스 API를 호출하지 않습니다. 통합 테스트가 필요한 경우 별도 파일로 분리하고 테스트넷을 사용하세요.

### 부동소수점 비교
부동소수점 비교 시 `math.Abs`를 사용하여 오차 범위 내에서 비교:

```go
if math.Abs(result - expected) > 0.01 {
    t.Errorf("Expected %.2f, got %.2f", expected, result)
}
```

## CI/CD 통합

### GitHub Actions 예시
```yaml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
        with:
          go-version: 1.23
      - run: go test ./... -v -cover
```

## 문제 해결

### 테스트 실패 시
1. `-v` 플래그로 상세 로그 확인
2. 개별 테스트 실행으로 원인 파악
3. 환경변수 설정 확인
4. 의존성 버전 확인

### 커버리지가 낮을 때
```bash
# 커버되지 않은 코드 확인
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## 추가 리소스

- [Go Testing 공식 문서](https://golang.org/pkg/testing/)
- [Table Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [Go Test Best Practices](https://go.dev/blog/table-driven-tests)
