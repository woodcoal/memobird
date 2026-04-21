package cmd

import (
	"fmt"
	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "登录咕咕机账户",
	Long:  `登录咕咕机账户并缓存登录凭证(cookies)，无需每次输入密码`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 检查是否已有有效的 cookies
		cookies, err := internal.LoadCookies()
		if err == nil && cookies != nil && internal.IsCookiesValid(cookies.Cookies) {
			fmt.Println("已登录，是否重新登录? (y/n)")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "y" && confirm != "Y" {
				return nil
			}
		}

		// 提示用户输入用户名和密码
		fmt.Print("请输入用户名(手机号): ")
		var userCode string
		fmt.Scanln(&userCode)

		fmt.Print("请输入密码: ")
		var userPwd string
		fmt.Scanln(&userPwd)

		if userCode == "" || userPwd == "" {
			return fmt.Errorf("用户名和密码不能为空")
		}

		// 执行登录
		cached, err := internal.DoLogin(userCode, userPwd)
		if err != nil {
			return fmt.Errorf("登录失败: %w", err)
		}

		fmt.Println("登录成功！凭证已缓存。")
		_ = cached
		return nil
	},
}