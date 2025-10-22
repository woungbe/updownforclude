@echo off
echo ========================================
echo Binance Real API Tests (Testnet)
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

echo Running real API tests...
echo.

go test -tags=real ./binance -v -timeout 30s

echo.
echo ========================================
echo Tests completed!
echo ========================================
pause
