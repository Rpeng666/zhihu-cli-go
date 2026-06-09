package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"zhihu-cli-go/cmd/zhihu/commands"
	"zhihu-cli-go/internal/env"
)

var version = "0.2.2"

const usageTemplate = `用法:{{if .Runnable}}
  {{replace .UseLine "[flags]" "[选项]"}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [命令]{{end}}{{if gt (len .Aliases) 0}}

别名:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

示例:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

可用命令:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

选项:
{{.LocalFlags.FlagUsages | trimRightSpace}}{{end}}{{if .HasAvailableInheritedFlags}}

全局选项:
{{.InheritedFlags.FlagUsages | trimRightSpace}}{{end}}{{if .HasAvailableSubCommands}}

使用 "{{.CommandPath}} [命令] --help" 查看命令详情。{{end}}
`

func main() {
	env.Load()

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
	commands.RegisterExport(root)

	root.SetUsageTemplate(usageTemplate)
	cobra.AddTemplateFunc("replace", strings.ReplaceAll)

	// Override built-in help/version flag and subcommand descriptions.
	root.InitDefaultHelpFlag()
	root.InitDefaultVersionFlag()
	root.InitDefaultHelpCmd()
	if f := root.Flags().Lookup("version"); f != nil {
		f.Usage = "显示版本号"
	}
	if helpCmd, _, err := root.Find([]string{"help"}); err == nil && helpCmd != nil {
		helpCmd.Short = "查看命令帮助"
		helpCmd.Long = "查看任意命令的详细帮助信息。"
	}
	localizeHelpFlags(root)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// localizeHelpFlags replaces cobra's English "help for X" usage on every command.
func localizeHelpFlags(cmd *cobra.Command) {
	cmd.InitDefaultHelpFlag()
	if f := cmd.Flags().Lookup("help"); f != nil {
		f.Usage = "显示帮助信息"
	}
	for _, sub := range cmd.Commands() {
		localizeHelpFlags(sub)
	}
}
