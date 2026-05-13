// Memobird CLI - 咕咕机跨平台命令行工具
// 仓库地址: https://github.com/woodcoal/memobird
// 作者: 木炭 (woodcoal)
// 许可证: MIT License
// Copyright (c) 2025 木炭 (woodcoal). All rights reserved.

package cmd

import (
	"fmt"
	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "查看登录状态和设备列表",
	Long:  `查看当前登录状态和绑定的咕咕机设备列表`,
	RunE: func(cmd *cobra.Command, args []string) error {
		userInfo, err := internal.GetCachedUserInfo()
		if err != nil {
			return fmt.Errorf("未登录,请先运行 memobird login 登录")
		}

		fmt.Printf("用户: %s\n", userInfo.UserName)

		devices := userInfo.SmartCores
		if len(devices) > 0 {
			fmt.Println("设备列表:")
			for i, d := range devices {
				fmt.Printf("[%d] %s\n", i, d.SmartName)
			}
		} else {
			fmt.Println("未绑定任何设备")
		}

		return nil
	},
}
