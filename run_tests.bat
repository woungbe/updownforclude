@echo off
echo ========================================
echo Running All Tests
echo ========================================
echo.

echo [1/4] Testing Config Package...
go test ./config -v
echo.

echo [2/4] Testing Service Package...
go test ./service -v
echo.

echo [3/4] Testing WebSocket Package...
go test ./websocket -v
echo.

echo [4/4] Testing Binance API Package...
go test ./binance -v
echo.

echo ========================================
echo Test Coverage Summary
echo ========================================
go test ./... -cover
echo.

echo ========================================
echo All Tests Completed!
echo ========================================
pause
