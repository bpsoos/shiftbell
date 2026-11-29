package account

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/bpsoos/shiftbell/internal/app"
	"github.com/bpsoos/shiftbell/internal/appcfg"
	"github.com/bpsoos/shiftbell/internal/cliusage"
	"github.com/bpsoos/shiftbell/internal/logging"
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/passwordhash"
	accountspersistence "github.com/bpsoos/shiftbell/internal/persistence/accounts"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	"github.com/bpsoos/shiftbell/internal/service/passwordvalidation"
	"github.com/bpsoos/shiftbell/internal/service/usernamevalidation"
	"github.com/urfave/cli/v3"
)

func addCommand() *cli.Command {
	return &cli.Command{
		Name: "add",
		Arguments: []cli.Argument{
			&cli.StringArg{Name: "username", Required: true, UsageText: "<username>"},
		},
		HideHelpCommand: true,
		OnUsageError:    cliusage.OnUsageError,
		Action:          add,
	}
}

func add(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		return cliusage.Error(cmd, "account add takes exactly one username")
	}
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
	account, err := service.Create(ctx, &models.CreateParams{
		Username: cmd.StringArg("username"),
		Password: password,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Created account %q.\n", account.Username)
	return nil
}
