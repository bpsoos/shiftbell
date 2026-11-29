package accounts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

func (p *Persister) LookupCredential(
	ctx context.Context,
	username string,
) (*models.Credential, error) {
	var credential models.Credential
	err := p.db.GetContext(ctx, &credential,
		`SELECT id, password_hash FROM accounts WHERE username = ?`, username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("look up account credential: %w", err)
	}
	return &credential, nil
}
