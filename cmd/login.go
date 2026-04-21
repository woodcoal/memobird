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
	Long:  `登录咕咕机账户并缓存登录凭证(cookies)，无需每次输入密码`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 检查是否已有有效的 cookies
		cookies, err := internal.LoadCookies()
		if err == nil && cookies != nil && internal.IsCookiesValid(cookies.Cookies) {
			fmt.Println("当前已登录状态")
			fmt.Println("如需重新登录，请使用: memobird login -u 手机号 -p 密码")
			if userCode == "" {
				return nil
			}
		}

		// 如果没有提供参数，提示用户
		if userCode == "" || userPwd == "" {
			return fmt.Errorf("请提供用户名和密码: memobird login -u 手机号 -p 密码")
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

func init() {
	loginCmd.Flags().StringVarP(&userCode, "user", "u", "", "用户名(手机号)")
	loginCmd.Flags().StringVarP(&userPwd, "password", "p", "", "密码")
}