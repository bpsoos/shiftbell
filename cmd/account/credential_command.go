package account

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/bpsoos/shiftbell/internal/app"
	"github.com/bpsoos/shiftbell/internal/appcfg"
	"github.com/bpsoos/shiftbell/internal/cliusage"
	"github.com/bpsoos/shiftbell/internal/logging"
	"github.com/bpsoos/shiftbell/internal/passwordhash"
	accountspersistence "github.com/bpsoos/shiftbell/internal/persistence/accounts"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	"github.com/bpsoos/shiftbell/internal/service/passwordvalidation"
	"github.com/bpsoos/shiftbell/internal/service/usernamevalidation"
	"github.com/urfave/cli/v3"
)

type credentialAction func(ctx context.Context, service *accounts.Service, username, password string) error

func commandWithPasswordInput(name string, action credentialAction) *cli.Command {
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
			return runWithPasswordInput(ctx, cmd.StringArg("username"), action)
		},
	}
}

func runWithPasswordInput(
	ctx context.Context,
	username string,
	action credentialAction,
) error {
	path, err := appcfg.LoadDatabaseFilepath()
	if err != nil {
		return err
	}
	password, err := readAccountPassword()
	if err != nil {
		return err
	}

	logger := logging.Configure(
		logging.Config{Handler: logging.HandlerConsole, Level: slog.LevelWarn},
	)
	db, err := app.OpenDatabase(path)
	if err != nil {
		return fmt.Errorf("open account database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("closing account database", "err", err)
		}
	}()

	service := accounts.NewService(&accounts.Deps{
		Persister: accountspersistence.NewPersister(
			&accountspersistence.Deps{Db: db},
		),
		UsernameValidator: usernamevalidation.New(
			usernamevalidation.Config{MaxLength: 200},
		),
		PasswordValidator: passwordvalidation.New(),
		PasswordHasher:    passwordhash.NewHasher(),
	})
	return action(ctx, service, username, password)
}
