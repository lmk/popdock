@echo off
setlocal
where go >nul 2>nul
if errorlevel 1 (
  echo Go is not installed. Install it from https://go.dev/dl/ and try again.
  exit /b 1
)
if not exist dist mkdir dist
set GOOS=windows
set GOARCH=amd64
go build -ldflags "-H windowsgui -s -w" -o dist\popdock.exe .
if errorlevel 1 (
  echo Build failed.
  exit /b 1
)
echo built: dist\popdock.exe
