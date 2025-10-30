@echo off
cls
echo.
echo ============================================================
echo Multi-Round Entry Test Suite
echo ============================================================
echo.

echo [Test 1/2] Testing Entry Margins Calculation...
echo ------------------------------------------------------------
go test -v ./service -run TestMultiRoundEntryMargins
if errorlevel 1 (
    echo Test 1 FAILED!
    pause
    exit /b 1
)
echo Test 1 PASSED!
echo.

echo [Test 2/2] Testing Multi-Round Entry Simulation...
echo ------------------------------------------------------------
go test -v ./service -run TestMultiRoundEntrySimulation
if errorlevel 1 (
    echo Test 2 FAILED!
    pause
    exit /b 1
)
echo Test 2 PASSED!
echo.

echo ============================================================
echo All tests completed successfully!
echo ============================================================
echo.
pause
