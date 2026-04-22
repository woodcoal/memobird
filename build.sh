#!/bin/bash

# 咕咕机 CLI 跨平台编译脚本

set -e

OUTPUT_DIR="cli"

# 创建输出目录
mkdir -p "$OUTPUT_DIR"

echo "开始编译咕咕机 CLI..."

# Windows
echo "编译 Windows amd64..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -buildvcs=false -o "$OUTPUT_DIR/memobird-windows-amd64.exe" .
echo "编译 Windows arm64..."
GOOS=windows GOARCH=arm64 go build -ldflags="-s -w" -buildvcs=false -o "$OUTPUT_DIR/memobird-windows-arm64.exe" .

# macOS
echo "编译 macOS amd64..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -buildvcs=false -o "$OUTPUT_DIR/memobird-darwin-amd64" .
echo "编译 macOS arm64..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -buildvcs=false -o "$OUTPUT_DIR/memobird-darwin-arm64" .

# Linux
echo "编译 Linux amd64..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -buildvcs=false -o "$OUTPUT_DIR/memobird-linux-amd64" .
echo "编译 Linux arm64..."
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -buildvcs=false -o "$OUTPUT_DIR/memobird-linux-arm64" .

# 设置可执行权限
chmod +x "$OUTPUT_DIR/memobird-darwin-amd64"
chmod +x "$OUTPUT_DIR/memobird-darwin-arm64"
chmod +x "$OUTPUT_DIR/memobird-linux-amd64"
chmod +x "$OUTPUT_DIR/memobird-linux-arm64"

echo ""
echo "编译完成！"
echo ""
ls -lh "$OUTPUT_DIR"
