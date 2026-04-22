@echo off
chcp 65001 >nul
REM 咕咕机 CLI 跨平台编译脚本 (Windows)

set OUTPUT_DIR=cli

REM 创建输出目录
if not exist "%OUTPUT_DIR%" mkdir "%OUTPUT_DIR%"

echo 开始编译咕咕机 CLI...

REM Windows
echo 编译 Windows amd64...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -buildvcs=false -o "%OUTPUT_DIR%\memobird-windows-amd64.exe" .

echo 编译 Windows arm64...
set GOARCH=arm64
go build -ldflags="-s -w" -buildvcs=false -o "%OUTPUT_DIR%\memobird-windows-arm64.exe" .

REM macOS
echo 编译 macOS amd64...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -buildvcs=false -o "%OUTPUT_DIR%\memobird-darwin-amd64" .

echo 编译 macOS arm64...
set GOARCH=arm64
go build -ldflags="-s -w" -buildvcs=false -o "%OUTPUT_DIR%\memobird-darwin-arm64" .

REM Linux
echo 编译 Linux amd64...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -buildvcs=false -o "%OUTPUT_DIR%\memobird-linux-amd64" .

echo 编译 Linux arm64...
set GOARCH=arm64
go build -ldflags="-s -w" -buildvcs=false -o "%OUTPUT_DIR%\memobird-linux-arm64" .

echo.
echo 编译完成！
echo.
dir "%OUTPUT_DIR%"