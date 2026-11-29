package account

import (
	"github.com/bpsoos/shiftbell/internal/cliusage"
	"github.com/urfave/cli/v3"
)

func Command() *cli.Command {
	return &cli.Command{
		Name: "account",
		Commands: []*cli.Command{
			commandWithPasswordInput("add", add),
			commandWithPasswordInput("password", changePassword),
		},
		Action:       cliusage.RequireSubcommand,
		OnUsageError: cliusage.OnUsageError,
	}
}
