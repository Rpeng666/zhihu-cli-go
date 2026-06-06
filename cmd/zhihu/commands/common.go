package commands

import (
	"fmt"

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
