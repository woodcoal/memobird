package cmd

import (
	"fmt"
	"strings"
	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var (
	deviceIndex int
	qrCode     bool
	imgPrint   bool
	force      bool
	printUser  string
	printPwd   string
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

		// 模式一：使用 -u -p 参数直接重新登录
		if printUser != "" && printPwd != "" {
			config, err = internal.DoLogin(printUser, printPwd)
			if err != nil {
				return fmt.Errorf("登录失败: %w", err)
			}
			userInfo = config.UserInfo
		} else {
			// 模式二：从缓存读取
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

		// 判断是否需要 markdown 转 HTML
		if !qrCode && !imgPrint && !noMarkdown && isMarkdownContent(content) {
			html := convertMarkdownToHTML(content)
			if html != "" {
				printContent = html
			}
		}

		// 处理二维码
		if qrCode {
			qrURL, err := internal.CreateQRCode(userInfo.UserCode, content)
			if err != nil {
				return fmt.Errorf("生成二维码失败: %w", err)
			}
			printContent = fmt.Sprintf("<center><img src='%s' width='320' height='320' /></center>", qrURL)
		}

		// 处理图片
		if imgPrint {
			printContent = fmt.Sprintf("<center><img src='%s' /></center>", content)
		}

		// 执行打印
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

// joinArgs 将多个参数拼接为字符串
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
	indicators := []string{"#", "**", "__", "`", "```", "- ", "+ ", "1. ", "> ", "---", "==", "["}
	for _, ind := range indicators {
		if strings.Contains(content, ind) {
			return true
		}
	}
	return false
}

// convertMarkdownToHTML 简单的 markdown 转 HTML
func convertMarkdownToHTML(content string) string {
	lines := strings.Split(content, "\n")
	var result strings.Builder

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// 标题
		if strings.HasPrefix(trimmed, "### ") {
			result.WriteString(fmt.Sprintf("<h3>%s</h3>", strings.TrimPrefix(trimmed, "### ")))
			continue
		} else if strings.HasPrefix(trimmed, "## ") {
			result.WriteString(fmt.Sprintf("<h2>%s</h2>", strings.TrimPrefix(trimmed, "## ")))
			continue
		} else if strings.HasPrefix(trimmed, "# ") {
			result.WriteString(fmt.Sprintf("<h1>%s</h1>", strings.TrimPrefix(trimmed, "# ")))
			continue
		}

		// 分割线
		if strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "===") {
			result.WriteString("<hr/>")
			continue
		}

		// 引用
		if strings.HasPrefix(trimmed, "> ") {
			result.WriteString(fmt.Sprintf("<blockquote>%s</blockquote>", strings.TrimPrefix(trimmed, "> ")))
			continue
		}

		// 列表
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "+ ") {
			result.WriteString(fmt.Sprintf("<li>%s</li>", strings.TrimPrefix(trimmed, "- ")))
			continue
		}

		// 有序列表
		if len(trimmed) > 2 && trimmed[1] == '.' {
			result.WriteString(fmt.Sprintf("<li>%s</li>", trimmed[2:]))
			continue
		}

		// 代码块
		if strings.HasPrefix(trimmed, "```") {
			continue
		}

		// 行内代码
		line = strings.ReplaceAll(line, "`", "")
		// 粗体 **text** 或 __text__
		line = strings.ReplaceAll(line, "**", "<strong>")
		line = strings.ReplaceAll(line, "__", "<strong>")
		line = strings.ReplaceAll(line, "<strong><strong>", "<strong>")
		line = strings.ReplaceAll(line, "</strong>", "</strong>")
		// 斜体 *text* 或 _text_
		line = strings.ReplaceAll(line, "*", "<em>")
		line = strings.ReplaceAll(line, "_", "<em>")
		line = strings.ReplaceAll(line, "<em><em>", "<em>")
		line = strings.ReplaceAll(line, "</em>", "</em>")
		// 链接 [text](url)
		for strings.Contains(line, "[") && strings.Contains(line, "](") {
			start := strings.Index(line, "[")
			mid := strings.Index(line, "](")
			end := strings.Index(line, ")")
			if start < mid && mid < end {
				linkText := line[start+1 : mid]
				linkURL := line[mid+2 : end]
				old := fmt.Sprintf("[%s](%s)", linkText, linkURL)
				new := fmt.Sprintf("<a href='%s'>%s</a>", linkURL, linkText)
				line = strings.Replace(line, old, new, 1)
			} else {
				break
			}
		}

		result.WriteString(fmt.Sprintf("<p>%s</p>", line))
	}

	return result.String()
}