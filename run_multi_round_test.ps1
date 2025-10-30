# UTF-8 인코딩 설정
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8

Clear-Host
Write-Host ""
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host "🧪 Multi-Round Entry Test Suite" -ForegroundColor Cyan
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host ""

# 스크립트 위치로 이동
Set-Location $PSScriptRoot

# Test 1: Entry Margins Calculation
Write-Host "[Test 1/2] Testing Entry Margins Calculation..." -ForegroundColor Yellow
Write-Host "------------------------------------------------------------" -ForegroundColor Gray
go test -v ./service -run TestMultiRoundEntryMargins
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Test 1 FAILED!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit $LASTEXITCODE
}
Write-Host "✅ Test 1 PASSED!" -ForegroundColor Green
Write-Host ""

# Test 2: Multi-Round Entry Simulation
Write-Host "[Test 2/2] Testing Multi-Round Entry Simulation..." -ForegroundColor Yellow
Write-Host "------------------------------------------------------------" -ForegroundColor Gray
go test -v ./service -run TestMultiRoundEntrySimulation
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Test 2 FAILED!" -ForegroundColor Red
    Read-Host "Press Enter to exit"
    exit $LASTEXITCODE
}
Write-Host "✅ Test 2 PASSED!" -ForegroundColor Green
Write-Host ""

Write-Host "============================================================" -ForegroundColor Cyan
Write-Host "✅ All tests completed successfully!" -ForegroundColor Green
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host ""

Read-Host "Press Enter to exit"
