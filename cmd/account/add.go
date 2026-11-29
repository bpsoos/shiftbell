package account

import (
	"context"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
)

func add(
	ctx context.Context,
	service *accounts.Service,
	username, password string,
) error {
	account, err := service.Create(ctx, &models.CreateParams{
		Username: username,
		Password: password,
	})
	if err != nil {
		return err
	}
	fmt.Printf(
		"Created account %q. Restart the server to require sign-in.\n",
		account.Username,
	)
	return nil
}
