package accounts

import (
	"context"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

func (p *Persister) UpdatePasswordHash(
	ctx context.Context,
	username, passwordHash string,
) error {
	result, err := p.db.ExecContext(ctx,
		`UPDATE accounts SET password_hash = ? WHERE username = ?`,
		passwordHash, username,
	)
	if err != nil {
		return fmt.Errorf("update account password hash: %w", err)
	}
	matched, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read updated account count: %w", err)
	}
	if matched == 0 {
		return models.ErrNotFound
	}
	return nil
}
