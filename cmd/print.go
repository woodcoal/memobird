package cmd

import (
	"fmt"
	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var (
	deviceIndex int
	qrCode      bool
	imgPrint    bool
)

var printCmd = &cobra.Command{
	Use:   "print [内容]",
	Short: "打印文本到咕咕机",
	Long:  `将文本内容发送到咕咕机打印`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cookies, err := internal.LoadCookies()
		if err != nil {
			return fmt.Errorf("未登录,请先运行 memobird login 登录")
		}

		if !internal.IsCookiesValid(cookies.Cookies) {
			return fmt.Errorf("登录已失效,请重新运行 memobird login 登录")
		}

		content := args[0]
		if len(args) > 1 {
			content = args[0]
			for i := 1; i < len(args); i++ {
				content += " " + args[i]
			}
		}

		printContent := content

		if qrCode {
			qrURL, err := internal.CreateQRCode(cookies.Cookies, content)
			if err != nil {
				return fmt.Errorf("生成二维码失败: %w", err)
			}
			printContent = fmt.Sprintf("<image src=%s />", qrURL)
		}

		if imgPrint {
			printContent = fmt.Sprintf("<image src=%s />", content)
		}

		err = internal.PrintContent(cookies.Cookies, printContent, deviceIndex)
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
}