Write-Host "Cleaning Go cache..." -ForegroundColor Yellow
go clean -cache -testcache

Write-Host "`nChecking Go environment..." -ForegroundColor Yellow
go env GOOS GOARCH

Write-Host "`nRunning Test 1: Entry Margins..." -ForegroundColor Cyan
go test -v ./service -run TestMultiRoundEntryMargins

Write-Host "`nRunning Test 2: Multi-Round Simulation..." -ForegroundColor Cyan
go test -v ./service -run TestMultiRoundEntrySimulation

Write-Host "`nDone!" -ForegroundColor Green
Read-Host "Press Enter to exit"
