package commands

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"zhihu-cli-go/internal/client"
)

// newClient is a shared factory used by all commands.
func newClient() (*client.Client, error) {
	return client.New()
}

// exactArgs returns a cobra PositionalArgs validator with a Chinese error message.
func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) == n {
			return nil
		}
		return fmt.Errorf("需要 %d 个参数，实际收到 %d 个\n用法: %s", n, len(args), cmd.UseLine())
	}
}

// rangeArgs returns a cobra PositionalArgs validator with a Chinese error message.
func rangeArgs(min, max int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) >= min && len(args) <= max {
			return nil
		}
		return fmt.Errorf("需要 %d 到 %d 个参数，实际收到 %d 个\n用法: %s", min, max, len(args), cmd.UseLine())
	}
}

// withSignature appends a zhihu-cli-go attribution footer to content.
func withSignature(content string) string {
	const sig = `<p><br/><small>发布自 <a href="https://github.com/rpeng666/zhihu-cli-go">zhihu-cli-go</a></small></p>`
	return content + "\n" + sig
}
// Returns an error if no content source is provided.
func resolveContent(args []string, argIdx int, file string) (string, error) {
	if file != "" {
		var data []byte
		var err error
		if file == "-" {
			data, err = io.ReadAll(os.Stdin)
		} else {
			data, err = os.ReadFile(file)
		}
		if err != nil {
			return "", fmt.Errorf("读取内容失败: %w", err)
		}
		return string(data), nil
	}
	if argIdx < len(args) && args[argIdx] != "" {
		return args[argIdx], nil
	}
	return "", fmt.Errorf("请提供内容：作为参数传入，或用 --file <路径> / --file - (stdin)")
}
