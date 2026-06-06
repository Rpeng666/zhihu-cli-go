package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"zhihu-cli-go/internal/auth"
	"zhihu-cli-go/internal/config"
	"zhihu-cli-go/internal/display"
)

func RegisterAuth(root *cobra.Command) {
	root.AddCommand(cmdLogin(), cmdLogout(), cmdStatus(), cmdWhoami())
}

func cmdLogin() *cobra.Command {
	var qrcode bool
	var cookie string
	var cookieFile string
	var debug bool

	cmd := &cobra.Command{
		Use:   "login",
		Short: "登录知乎",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cookieFile != "" {
				data, err := os.ReadFile(cookieFile)
				if err != nil {
					return fmt.Errorf("读取 cookie 文件失败: %w", err)
				}
				return loginWithCookie(strings.TrimSpace(string(data)))
			}
			if cookie != "" {
				return loginWithCookie(cookie)
			}
			_ = qrcode
			return loginWithQR(debug)
		},
	}
	cmd.Flags().BoolVarP(&qrcode, "qrcode", "q", false, "扫码登录（默认）")
	cmd.Flags().StringVarP(&cookie, "cookie", "c", "", "粘贴 Cookie 字符串登录")
	cmd.Flags().StringVarP(&cookieFile, "cookie-file", "f", "", "从文件读取 Cookie（文件内容为 cookie 字符串）")
	cmd.Flags().BoolVar(&debug, "debug", false, "打印轮询原始响应（诊断用）")
	return cmd
}

func loginWithQR(debug bool) error {
	display.PrintInfo("正在生成二维码，请稍候...")
	printFn := func(s string) { fmt.Println(s) }
	var cookies *auth.Cookies
	var err error
	if debug {
		cookies, err = auth.QRLoginDebug(printFn)
	} else {
		cookies, err = auth.QRLogin(printFn)
	}
	if err != nil {
		return err
	}
	if err := cookies.Save(); err != nil {
		return fmt.Errorf("保存 cookie 失败: %w", err)
	}
	display.PrintSuccess("登录成功！Cookie 已保存至 " + config.CookieFile())
	return nil
}

func loginWithCookie(raw string) error {
	cookies, err := auth.ParseCookieString(raw)
	if err != nil {
		return err
	}
	if err := cookies.Save(); err != nil {
		return fmt.Errorf("保存 cookie 失败: %w", err)
	}
	display.PrintSuccess("Cookie 已保存至 " + config.CookieFile())
	return nil
}

func cmdLogout() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "退出登录（删除本地 Cookie）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := auth.Clear(); err != nil {
				return err
			}
			display.PrintSuccess("已退出登录")
			return nil
		},
	}
}

func cmdStatus() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "查看本地登录状态（不联网）",
		Run: func(cmd *cobra.Command, args []string) {
			cookies, err := auth.Load()
			if err != nil {
				display.PrintWarning("未登录：" + err.Error())
				os.Exit(1)
			}
			_ = cookies
			display.PrintSuccess("已登录（Cookie 有效）")
			display.PrintInfo("配置目录: " + config.ConfigDir())
		},
	}
}

func cmdWhoami() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "whoami",
		Short: "查看当前登录用户信息",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			user, err := c.GetMe(cmd.Context())
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(user)
			}
			fmt.Println(display.Header("  当前用户  "))
			fmt.Printf("%s  %s\n", display.Bold(user.Name), display.Dim("@"+user.URLToken))
			fmt.Println(display.Dim(user.Headline))
			fmt.Println()
			fmt.Println(display.StatsLine(
				"回答", display.FormatCount(user.AnswerCount),
				"文章", display.FormatCount(user.ArticlesCount),
				"粉丝", display.FormatCount(user.FollowerCount),
				"获赞", display.FormatCount(user.VoteupCount),
			))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

// printJSON marshals v to indented JSON and prints to stdout.
func printJSON(v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}
