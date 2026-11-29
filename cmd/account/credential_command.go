package account

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/bpsoos/shiftbell/internal/app"
	"github.com/bpsoos/shiftbell/internal/logging"
	"github.com/bpsoos/shiftbell/internal/passwordhash"
	accountspersistence "github.com/bpsoos/shiftbell/internal/persistence/accounts"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	"github.com/bpsoos/shiftbell/internal/service/passwordvalidation"
	"github.com/bpsoos/shiftbell/internal/service/usernamevalidation"
)

type credentialAction func(ctx context.Context, service *accounts.Service, username, password string) error

func withPasswordInput(action credentialAction) usernameAction {
	return func(ctx context.Context, path, username string) error {
		password, err := readAccountPassword()
		if err != nil {
			return err
		}
		service, closeDB, err := openAccountService(path)
		if err != nil {
			return err
		}
		defer closeDB()
		return action(ctx, service, username, password)
	}
}

func openAccountService(path string) (*accounts.Service, func(), error) {
	logger := logging.Configure(
		logging.Config{Handler: logging.HandlerConsole, Level: slog.LevelWarn},
	)
	db, err := app.OpenDatabase(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open account database: %w", err)
	}
	closeDB := func() {
		if err := db.Close(); err != nil {
			logger.Error("closing account database", "err", err)
		}
	}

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
	return service, closeDB, nil
}
