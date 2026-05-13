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

var (
	userCode string
	userPwd  string
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "登录咕咕机账户",
	Long:  `登录咕咕机账户并缓存登录凭证(cookies)和设备信息`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if userCode == "" || userPwd == "" {
			return fmt.Errorf("请提供用户名和密码: memobird login -u 手机号 -p 密码")
		}

		config, err := internal.DoLogin(userCode, userPwd)
		if err != nil {
			return fmt.Errorf("登录失败: %w", err)
		}

		fmt.Printf("登录成功！用户: %s, 设备数量: %d\n", config.UserInfo.UserName, len(config.UserInfo.SmartCores))
		return nil
	},
}

func init() {
	loginCmd.Flags().StringVarP(&userCode, "user", "u", "", "用户名(手机号)")
	loginCmd.Flags().StringVarP(&userPwd, "password", "p", "", "密码")
}
