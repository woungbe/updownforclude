@echo off
echo Cleaning Go cache and temp files...
go clean -cache -testcache -modcache
echo.
echo Cache cleaned!
echo.
echo Running tests...
go test -v ./service -run TestMultiRoundEntryMargins
echo.
pause
