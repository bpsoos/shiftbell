package account

import (
	"context"

	"github.com/bpsoos/shiftbell/internal/appcfg"
	"github.com/bpsoos/shiftbell/internal/cliusage"
	"github.com/urfave/cli/v3"
)

func Command() *cli.Command {
	return &cli.Command{
		Name: "account",
		Commands: []*cli.Command{
			usernameCommand("add", withPasswordInput(add)),
			usernameCommand("password", withPasswordInput(changePassword)),
			usernameCommand("delete", deleteAccount),
		},
		Action:       cliusage.RequireSubcommand,
		OnUsageError: cliusage.OnUsageError,
	}
}

type usernameAction func(ctx context.Context, databasePath, username string) error

func usernameCommand(name string, action usernameAction) *cli.Command {
	return &cli.Command{
		Name: name,
		Arguments: []cli.Argument{
			&cli.StringArg{Name: "username", Required: true, UsageText: "<username>"},
		},
		HideHelpCommand: true,
		OnUsageError:    cliusage.OnUsageError,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Present() {
				return cliusage.Error(cmd, "account "+name+" takes exactly one username")
			}
			path, err := appcfg.LoadDatabaseFilepath()
			if err != nil {
				return err
			}
			return action(ctx, path, cmd.StringArg("username"))
		},
	}
}
