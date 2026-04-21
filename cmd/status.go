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
		// 检查是否已登录
		cookies, err := internal.LoadCookies()
		if err != nil {
			return fmt.Errorf("未登录,请先运行 memobird login 登录")
		}

		if !internal.IsCookiesValid(cookies.Cookies) {
			return fmt.Errorf("登录已失效,请重新运行 memobird login 登录")
		}

		// 获取用户信息
		userInfo, err := internal.GetUserInfo(cookies.Cookies)
		if err != nil {
			return fmt.Errorf("获取用户信息失败: %w", err)
		}

		// 解析并格式化输出
		var resp map[string]interface{}
		if err := json.Unmarshal([]byte(userInfo), &resp); err != nil {
			return fmt.Errorf("解析用户信息失败: %w", err)
		}

		fmt.Println("=== 用户状态 ===")
		if obj, ok := resp["obj"].(map[string]interface{}); ok {
			if userName, ok := obj["userName"].(string); ok {
				fmt.Printf("用户名: %s\n", userName)
			}
			if token, ok := obj["token"].(string); ok {
				fmt.Printf("Token: %s\n", token)
			}

			// 设备列表
			if guidList, ok := obj["guidList"].([]interface{}); ok && len(guidList) > 0 {
				fmt.Println("\n=== 设备列表 ===")
				for i, g := range guidList {
					if device, ok := g.(map[string]interface{}); ok {
						fmt.Printf("%d. 设备名称: %s\n", i+1, device["deviceName"])
						fmt.Printf("   GUID: %s\n", device["GUID"])
						fmt.Printf("   状态: %s\n", getDeviceStatus(device["deviceStatus"]))
					}
				}
			} else {
				fmt.Println("\n未绑定任何设备")
			}
		}

		return nil
	},
}

func getDeviceStatus(status interface{}) string {
	switch v := status.(type) {
	case float64:
		if v == 1 {
			return "在线"
		}
		return "离线"
	case int:
		if v == 1 {
			return "在线"
		}
		return "离线"
	default:
		return "未知"
	}
}