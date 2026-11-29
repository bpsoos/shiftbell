package account

import (
	"context"
	"fmt"
)

func deleteAccount(ctx context.Context, path, username string) error {
	service, closeDB, err := openAccountService(path)
	if err != nil {
		return err
	}
	defer closeDB()
	if err := service.Delete(ctx, username); err != nil {
		return err
	}
	fmt.Println("Account deleted.")
	return nil
}
