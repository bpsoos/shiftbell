package cliusage

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func Error(cmd *cli.Command, message string) error {
	return cli.Exit(
		fmt.Sprintf("%s\nSee '%s --help' for usage.", message, cmd.FullName()),
		2,
	)
}

func OnUsageError(_ context.Context, cmd *cli.Command, err error, _ bool) error {
	return Error(cmd, err.Error())
}

func RequireSubcommand(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		return Error(cmd, fmt.Sprintf("unknown command %q", cmd.Args().First()))
	}
	return Error(cmd, "a subcommand is required")
}
