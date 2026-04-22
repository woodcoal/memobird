package cmd

import (
	"fmt"
	"memobird/cmd/internal"

	"github.com/spf13/cobra"
)

var (
	deviceIndex int
	qrCode     bool
	imgPrint   bool
	force     bool
)

var printCmd = &cobra.Command{
	Use:   "print [内容]",
	Short: "打印文本到咕咕机",
	Long:  `将文本内容发送到咕咕机打印`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if force {
			if err := internal.RefreshConfig(); err != nil {
				return fmt.Errorf("刷新配置失败: %w", err)
			}
			fmt.Println("配置已刷新")
		}

		userInfo, err := internal.GetCachedUserInfo()
		if err != nil {
			return fmt.Errorf("未登录,请先运行 memobird login 登录")
		}

		devices := userInfo.SmartCores
		if len(devices) == 0 {
			return fmt.Errorf("未绑定任何设备")
		}

		if deviceIndex < 0 || deviceIndex >= len(devices) {
			return fmt.Errorf("设备索引无效，请使用 memobird status 查看可用设备")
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
			qrURL, err := internal.CreateQRCode(userInfo.UserCode, content)
			if err != nil {
				return fmt.Errorf("生成二维码失败: %w", err)
			}
			printContent = fmt.Sprintf("<center><img src='%s' width='320' height='320' /></center>", qrURL)
		}

		if imgPrint {
			printContent = fmt.Sprintf("<center><img src='%s' /></center>", content)
		}

		err = internal.PrintText(userInfo.UserId, userInfo.UserName, devices[deviceIndex].SmartGuid, printContent)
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
}