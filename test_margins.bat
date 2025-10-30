@echo off
echo Testing Entry Margins...
go test -v ./service -run TestMultiRoundEntryMargins
pause
