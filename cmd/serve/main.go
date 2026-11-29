package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/bpsoos/shiftbell/internal/app"
	"github.com/bpsoos/shiftbell/internal/appcfg"
	"github.com/bpsoos/shiftbell/internal/logging"
)

func main() {
	os.Exit(runCommand(os.Args[1:]))
}

func runCommand(args []string) int {
	serveCommandArgs := []string{"serve"}
	if len(args) == 0 || slices.Equal(args, serveCommandArgs) {
		return serve()
	}

	const exitUsageError = 2
	fmt.Fprintln(os.Stderr, "Usage: shiftbell [serve]")
	return exitUsageError
}

func serve() int {
	cfg, err := appcfg.Load()
	if err != nil {
		logging.Default().Error("loading app config", "err", err)
		return 1
	}
	logger := logging.Configure(logging.Config{Handler: cfg.LogHandler})
	db, err := app.OpenDatabase(cfg.DatabaseFilepath)
	if err != nil {
		logger.Error("opening database", "err", err)
		return 1
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("closing database", "err", err)
		}
	}()
	if err := app.Serve(cfg, db); err != nil {
		logger.Error("serving application", "err", err)
		return 1
	}
	return 0
}
