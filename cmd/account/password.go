package account

import (
	"context"
	"fmt"

	"github.com/bpsoos/shiftbell/internal/service/accounts"
)

func changePassword(
	ctx context.Context,
	service *accounts.Service,
	username, newPassword string,
) error {
	if err := service.ChangePassword(ctx, username, newPassword); err != nil {
		return err
	}
	fmt.Println("Account password changed.")
	return nil
}
