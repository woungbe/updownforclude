@echo off
echo Running Test 1...
go test -v ./service -run TestMultiRoundEntryMargins
echo.
echo Running Test 2...
go test -v ./service -run TestMultiRoundEntrySimulation
echo.
pause
