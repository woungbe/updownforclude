@echo off
echo ========================================
echo Binance User Data Real API Tests
echo ========================================
echo.

REM 환경변수 확인
if "%BINANCE_TESTNET_API_KEY%"=="" (
    echo [ERROR] BINANCE_TESTNET_API_KEY not set!
    echo.
    echo Please set environment variables:
    echo   set BINANCE_TESTNET_API_KEY=your-key
    echo   set BINANCE_TESTNET_API_SECRET=your-secret
    echo.
    pause
    exit /b 1
)

if "%BINANCE_TESTNET_API_SECRET%"=="" (
    echo [ERROR] BINANCE_TESTNET_API_SECRET not set!
    echo.
    pause
    exit /b 1
)

echo [OK] Environment variables are set
echo.
echo Select test to run:
echo   1. All User Data Tests
echo   2. Balance Only
echo   3. Positions Only
echo   4. Open Orders Only
echo   5. Complete Flow Test
echo   0. Exit
echo.

set /p choice="Enter choice (0-5): "

if "%choice%"=="0" exit /b 0

if "%choice%"=="1" (
    echo Running all User Data tests...
    go test -tags=real ./binance -v -run TestRealUserData -timeout 30s
) else if "%choice%"=="2" (
    echo Running Balance tests...
    go test -tags=real ./binance -v -run TestRealGetBalance -timeout 30s
) else if "%choice%"=="3" (
    echo Running Position tests...
    go test -tags=real ./binance -v -run TestRealGetPosition -timeout 30s
) else if "%choice%"=="4" (
    echo Running Open Orders tests...
    go test -tags=real ./binance -v -run TestRealGetOpenOrders -timeout 30s
) else if "%choice%"=="5" (
    echo Running Complete Flow test...
    go test -tags=real ./binance -v -run TestRealCompleteUserDataFlow -timeout 30s
) else (
    echo Invalid choice!
)

echo.
echo ========================================
echo Tests completed!
echo ========================================
pause
