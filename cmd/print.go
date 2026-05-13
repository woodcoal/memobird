// Memobird CLI - 咕咕机跨平台命令行工具
// 仓库地址: https://github.com/woodcoal/memobird
// 作者: 木炭 (woodcoal)
// 许可证: MIT License
// Copyright (c) 2025 木炭 (woodcoal). All rights reserved.

package cmd

import (
	"fmt"
	"strings"
	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var (
	deviceIndex int
	qrCode    bool
	imgPrint  bool
	force    bool
	printUser string
	printPwd  string
	noMarkdown bool
)

var printCmd = &cobra.Command{
	Use:   "print [内容]",
	Short: "打印文本到咕咕机",
	Long:  `将文本内容发送到咕咕机打印，纯文本默认尝试转为HTML格式打印`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		content := joinArgs(args)
		var config *internal.Config
		var userInfo *internal.CachedUserInfo
		var err error

		if printUser != "" && printPwd != "" {
			config, err = internal.DoLogin(printUser, printPwd)
			if err != nil {
				return fmt.Errorf("登录失败: %w", err)
			}
			userInfo = config.UserInfo
		} else {
			if force {
				if err := internal.RefreshConfig(); err != nil {
					return fmt.Errorf("刷新配置失败: %w", err)
				}
				fmt.Println("配置已刷新")
			}

			userInfo, err = internal.GetCachedUserInfo()
			if err != nil {
				return fmt.Errorf("未登录,请先运行 memobird login 登录")
			}
		}

		devices := userInfo.SmartCores
		if len(devices) == 0 {
			return fmt.Errorf("未绑定任何设备")
		}

		if deviceIndex < 0 || deviceIndex >= len(devices) {
			return fmt.Errorf("设备索引无效，可用设备数量: %d", len(devices))
		}

		printContent := content

		if !qrCode && !imgPrint && !noMarkdown && isMarkdownContent(content) {
			html := internal.MarkdownToHTML(content)
			if html != "" {
				printContent = html
			}
		}

		if qrCode {
			qrURL, err := internal.CreateQRCode(userInfo.UserCode, content)
			if err != nil {
				return fmt.Errorf("生成二维码失败: %w", err)
			}
			printContent = fmt.Sprintf("<center><img src='%s' width='320' height='320' /></center>", qrURL)
		}

		if imgPrint {
			printContent = fmt.Sprintf("<center><img src='%s' /></center>", content)
		}

		if config != nil {
			err = internal.PrintTextDirect(config.Cookies, userInfo.UserId, userInfo.UserName, devices[deviceIndex].SmartGuid, printContent)
		} else {
			err = internal.PrintText(userInfo.UserId, userInfo.UserName, devices[deviceIndex].SmartGuid, printContent)
		}

		if err != nil {
			return fmt.Errorf("打印失败: %w", err)
		}

		fmt.Println("打印任务已提交！")
		return nil
	},
}

func init() {
	printCmd.Flags().IntVarP(&deviceIndex, "index", "i", 0, "设备索引号")
	printCmd.Flags().BoolVarP(&qrCode, "qr", "q", false, "将内容转换为二维码打印")
	printCmd.Flags().BoolVarP(&imgPrint, "img", "", false, "使用图片URL打印")
	printCmd.Flags().BoolVarP(&force, "force", "f", false, "强制刷新用户信息和设备列表")
	printCmd.Flags().BoolVarP(&noMarkdown, "no-markdown", "", false, "禁止markdown转换，直接打印纯文本")
	printCmd.Flags().StringVarP(&printUser, "user", "u", "", "用户名(手机号)，直接登录模式")
	printCmd.Flags().StringVarP(&printPwd, "password", "p", "", "密码，直接登录模式")
}

func joinArgs(args []string) string {
	if len(args) == 0 {
		return ""
	}
	content := args[0]
	for i := 1; i < len(args); i++ {
		content += " " + args[i]
	}
	return content
}

// isMarkdownContent 判断内容是否包含 markdown 标记
func isMarkdownContent(content string) bool {
	indicators := []string{"#", "**", "__", "`", "```", "- ", "+ ", "1. ", "> ", "---", "==", "|", "||"}
	for _, ind := range indicators {
		if strings.Contains(content, ind) {
			return true
		}
	}
	return false
}
