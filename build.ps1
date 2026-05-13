# 咕咕机 CLI 跨平台编译脚本 (PowerShell)

$OutputDir = "cli"
if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

Write-Host "开始编译咕咕机 CLI..."

# Windows amd64
Write-Host "编译 Windows amd64..."
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -ldflags="-s -w" -buildvcs=false -o "$OutputDir/memobird-windows-amd64.exe" .

# Windows arm64
Write-Host "编译 Windows arm64..."
$env:GOARCH = "arm64"
go build -ldflags="-s -w" -buildvcs=false -o "$OutputDir/memobird-windows-arm64.exe" .

# macOS amd64
Write-Host "编译 macOS amd64..."
$env:GOOS = "darwin"
$env:GOARCH = "amd64"
go build -ldflags="-s -w" -buildvcs=false -o "$OutputDir/memobird-darwin-amd64" .

# macOS arm64
Write-Host "编译 macOS arm64..."
$env:GOARCH = "arm64"
go build -ldflags="-s -w" -buildvcs=false -o "$OutputDir/memobird-darwin-arm64" .

# Linux amd64
Write-Host "编译 Linux amd64..."
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -ldflags="-s -w" -buildvcs=false -o "$OutputDir/memobird-linux-amd64" .

# Linux arm64
Write-Host "编译 Linux arm64..."
$env:GOARCH = "arm64"
go build -ldflags="-s -w" -buildvcs=false -o "$OutputDir/memobird-linux-arm64" .

Write-Host ""
Write-Host "编译完成!"
Get-ChildItem $OutputDir