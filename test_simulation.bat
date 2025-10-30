@echo off
echo Testing Multi-Round Entry Simulation...
go test -v ./service -run TestMultiRoundEntrySimulation
pause
