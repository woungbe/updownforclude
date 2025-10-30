@echo off
echo Step 1: Clean cache
go clean -cache -testcache
echo.

echo Step 2: Check Go environment
go env GOOS GOARCH
echo.

echo Step 3: Build test
go test -c ./service
echo.

echo Step 4: Run test
go test -v ./service -run TestMultiRoundEntryMargins
echo.

pause
