package main

import (
	"context"
	"fmt"
	"os"

	"github.com/bpsoos/shiftbell/cmd/account"
	"github.com/bpsoos/shiftbell/cmd/serve"
	"github.com/bpsoos/shiftbell/internal/cliusage"
	"github.com/urfave/cli/v3"
)

func main() {
	root := &cli.Command{
		Name:         "shiftbell",
		Usage:        "cli",
		Commands:     []*cli.Command{serve.Command(), account.Command()},
		Action:       cliusage.RequireSubcommand,
		OnUsageError: cliusage.OnUsageError,
	}
	if len(os.Args) == 1 {
		root.DefaultCommand = "serve"
	}
	if err := root.Run(context.Background(), os.Args); err != nil {
		cli.HandleExitCoder(err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
