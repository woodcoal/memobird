// Memobird CLI - 咕咕机跨平台命令行工具
// 仓库地址: https://github.com/woodcoal/memobird
// 作者: 木炭 (woodcoal)
// 许可证: MIT License
// Copyright (c) 2025 木炭 (woodcoal). All rights reserved.

package cmd

import (
	"fmt"
	"memobird/cmd/internal"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "memobird",
	Short: "咕咕机 CLI 工具",
	Long:  `咕咕机跨平台 CLI，用于连接咕咕机云打印服务`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(printCmd)
	rootCmd.AddCommand(statusCmd)
}

func ensureConfigDir() error {
	configDir := internal.GetConfigDir()
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return fmt.Errorf("创建配置目录失败: %w", err)
		}
	}
	return nil
}
