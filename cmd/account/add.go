package account

import (
	"context"
	"errors"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

func add(ctx context.Context, path, username string) error {
	service, closeDB, err := openAccountService(path)
	if err != nil {
		return err
	}
	defer closeDB()
	exists, err := service.Exists(ctx, username)
	if err != nil {
		return err
	}
	if exists {
		fmt.Printf("Account %q already exists.\n", username)
		return nil
	}
	password, err := readAccountPassword()
	if err != nil {
		return err
	}
	account, err := service.Create(ctx, &models.CreateParams{
		Username: username,
		Password: password,
	})
	if errors.Is(err, models.ErrAlreadyExists) {
		exists, lookupErr := service.Exists(ctx, username)
		if lookupErr != nil {
			return lookupErr
		}
		if exists {
			fmt.Printf("Account %q already exists.\n", username)
			return nil
		}
	}
	if err != nil {
		return err
	}
	fmt.Printf(
		"Created account %q. Restart the server to require sign-in.\n",
		account.Username,
	)
	return nil
}
