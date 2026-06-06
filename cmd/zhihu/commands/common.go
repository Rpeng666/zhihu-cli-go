package commands

import (
	"zhihu-cli-go/internal/client"
)

// newClient is a shared factory used by all commands.
func newClient() (*client.Client, error) {
	return client.New()
}
