package cmd

import (
	"encoding/json"
	"fmt"
	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "查看登录状态和设备列表",
	Long:  `查看当前登录状态和绑定的咕咕机设备列表`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cookies, err := internal.LoadCookies()
		if err != nil {
			return fmt.Errorf("未登录,请先运行 memobird login 登录")
		}

		if !internal.IsCookiesValid(cookies.Cookies) {
			return fmt.Errorf("登录已失效,请重新运行 memobird login 登录")
		}

		userInfo, err := internal.GetUserInfo(cookies.Cookies)
		if err != nil {
			return fmt.Errorf("获取用户信息失败: %w", err)
		}

		var resp map[string]interface{}
		if err := json.Unmarshal([]byte(userInfo), &resp); err != nil {
			return fmt.Errorf("解析用户信息失败: %w", err)
		}

		fmt.Println("=== 用户状态 ===")
		if userName, ok := resp["userName"].(string); ok {
			fmt.Printf("用户名: %s\n", userName)
		}
		if userGgNumber, ok := resp["userGgNumber"].(string); ok {
			fmt.Printf("咕咕号: %s\n", userGgNumber)
		}

		if smartCores, ok := resp["smartCores"].([]interface{}); ok && len(smartCores) > 0 {
			fmt.Println("\n=== 设备列表 ===")
			for i, s := range smartCores {
				if device, ok := s.(map[string]interface{}); ok {
					fmt.Printf("%d. 设备名称: %s\n", i+1, device["smartName"])
					fmt.Printf("   GUID: %s\n", device["smartGuid"])
				}
			}
		} else {
			fmt.Println("\n未绑定任何设备")
		}

		return nil
	},
}