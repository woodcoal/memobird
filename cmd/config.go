// Memobird CLI - 咕咕机跨平台命令行工具
// 仓库地址: https://github.com/woodcoal/memobird
// 作者: 木炭 (woodcoal)
// 许可证: MIT License
// Copyright (c) 2025 木炭 (woodcoal). All rights reserved.

package cmd

import (
	"fmt"
	"strconv"

	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var (
	configKey   string
	configValue string
	configShow  bool
)

var configCmd = &cobra.Command{
	Use:   "config [key] [value]",
	Short: "查看或修改配置",
	Long: `查看或修改配置项

示例:
  memobird config                 # 显示所有配置
  memobird config doubleinterval  # 查看双次打印间隔
  memobird config doubleinterval 120  # 设置双次打印间隔为120秒`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := internal.LoadConfig()
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}

		// 显示所有配置
		if configShow || len(args) == 0 {
			fmt.Println("当前配置:")
			fmt.Printf("  doubleinterval: %d 秒 (超过此间隔打印将提交两次)\n", cfg.GetDoubleInterval().Seconds())
			fmt.Printf("  lastPrintAt: %d\n", cfg.LastPrintAt)
			if cfg.UserInfo != nil {
				fmt.Printf("  user: %s\n", cfg.UserInfo.UserName)
			}
			return nil
		}

		// 修改配置
		key := args[0]
		if len(args) < 2 {
			// 只显示单个配置项
			switch key {
			case "doubleinterval":
				fmt.Printf("doubleinterval: %d\n", cfg.GetDoubleInterval().Seconds())
			default:
				return fmt.Errorf("未知配置项: %s", key)
			}
			return nil
		}

		value := args[1]
		switch key {
		case "doubleinterval":
			v, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return fmt.Errorf("无效的值: %s", value)
			}
			cfg.DoubleInterval = v
		default:
			return fmt.Errorf("未知配置项: %s", key)
		}

		if err := internal.SaveConfig(cfg); err != nil {
			return fmt.Errorf("保存配置失败: %w", err)
		}

		fmt.Printf("已设置 %s = %s\n", key, value)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}
