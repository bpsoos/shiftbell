package accounts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

func (p *Persister) CreateSession(
	ctx context.Context,
	credential *models.Credential,
	digest []byte,
	lifetimeSeconds int64,
) error {
	result, err := p.db.ExecContext(ctx, `
		INSERT INTO account_sessions (token_digest, account_id, expires_at)
		SELECT ?, id, unixepoch() + ? FROM accounts WHERE id = ? AND password_hash = ?`,
		digest, lifetimeSeconds, credential.Id, credential.PasswordHash)
	if err != nil {
		return fmt.Errorf("create account session: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read created session count: %w", err)
	}
	if n == 0 {
		return models.ErrInvalidCredentials
	}
	return nil
}

func (p *Persister) LookupAccountBySessionDigest(
	ctx context.Context,
	digest []byte,
) (*models.Account, error) {
	var account models.Account
	err := p.db.GetContext(ctx, &account, `
		SELECT a.id, a.username FROM accounts a
		JOIN account_sessions s ON s.account_id = a.id
		WHERE s.token_digest = ? AND s.expires_at > unixepoch()`, digest)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrInvalidSession
	}
	if err != nil {
		return nil, fmt.Errorf("read session account: %w", err)
	}
	return &account, nil
}

func (p *Persister) RevokeSession(ctx context.Context, digest []byte) error {
	_, err := p.db.ExecContext(
		ctx,
		`DELETE FROM account_sessions WHERE token_digest = ?`,
		digest,
	)
	if err != nil {
		return fmt.Errorf("revoke account session: %w", err)
	}
	return nil
}
