// Memobird CLI - 咕咕机跨平台命令行工具
// 用于连接咕咕机云打印服务，支持文本、Markdown、二维码和图片打印。
//
// 仓库地址: https://github.com/woodcoal/memobird
// 作者: 木炭 (woodcoal)
// 许可证: MIT License
//
// Copyright (c) 2025 木炭 (woodcoal). All rights reserved.

package main

import (
	"memobird/cmd"
	"os"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
