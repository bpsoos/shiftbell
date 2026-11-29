package accounts

import (
	"context"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

func (p *Persister) Delete(ctx context.Context, username string) error {
	result, err := p.db.ExecContext(
		ctx,
		`DELETE FROM accounts WHERE username = ?`,
		username,
	)
	if err != nil {
		return fmt.Errorf("delete account row: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted account count: %w", err)
	}
	if deleted == 0 {
		return models.ErrNotFound
	}
	return nil
}
