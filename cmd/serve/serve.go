package serve

import (
	"context"

	"github.com/bpsoos/shiftbell/internal/app"
	"github.com/bpsoos/shiftbell/internal/appcfg"
	"github.com/bpsoos/shiftbell/internal/cliusage"
	"github.com/bpsoos/shiftbell/internal/logging"
	"github.com/urfave/cli/v3"
)

func Command() *cli.Command {
	return &cli.Command{
		Name:            "serve",
		HideHelpCommand: true,
		OnUsageError:    cliusage.OnUsageError,
		Action:          run,
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		return cliusage.Error(cmd, "serve takes no arguments")
	}
	cfg, err := appcfg.Load()
	if err != nil {
		logging.Default().Error("loading app config", "err", err)
		return cli.Exit("", 1)
	}
	logger := logging.Configure(logging.Config{Handler: cfg.LogHandler})
	db, err := app.OpenDatabase(cfg.DatabaseFilepath)
	if err != nil {
		logger.Error("opening database", "err", err)
		return cli.Exit("", 1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("closing database", "err", err)
		}
	}()
	if err := app.Serve(cfg, db); err != nil {
		logger.Error("serving application", "err", err)
		return cli.Exit("", 1)
	}
	return nil
}
