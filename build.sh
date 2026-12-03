#!/usr/bin/env bash
# 리눅스/맥/윈도우(Git Bash) 어디서든 윈도우 exe 를 크로스 컴파일합니다.
set -euo pipefail
mkdir -p dist
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o dist/taskdrawer.exe .
echo "built: dist/taskdrawer.exe"
