package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"zhihu-cli-go/cmd/zhihu/commands"
)

var version = "0.2.1"

func main() {
	root := &cobra.Command{
		Use:   "zhihu",
		Short: "知乎命令行工具 (Go 版)",
		Long: `zhihu-cli — 在终端里浏览和发布知乎内容

无需浏览器，本地 Cookie 认证，支持 JSON 输出，方便接入 AI Agent。`,
		Version:      version,
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}

	commands.RegisterAuth(root)
	commands.RegisterContent(root)
	commands.RegisterUser(root)
	commands.RegisterInteract(root)
	commands.RegisterExtra(root)

	// Override the built-in help command's English description.
	root.InitDefaultHelpCmd()
	if helpCmd, _, err := root.Find([]string{"help"}); err == nil && helpCmd != nil {
		helpCmd.Short = "查看命令帮助"
		helpCmd.Long = "查看任意命令的详细帮助信息。"
	}

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
