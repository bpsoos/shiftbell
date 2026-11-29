package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

const sessionLifetimeSeconds = 7 * 24 * 60 * 60

func (s *Service) IssueSession(
	ctx context.Context,
	username, password string,
) (string, error) {
	credential, _, err := s.verifyCredentials(ctx, username, password)
	if err != nil {
		return "", err
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(secret[:])
	digest := sha256.Sum256([]byte(token))
	if err := s.persister.CreateSession(
		ctx,
		credential,
		digest[:],
		sessionLifetimeSeconds,
	); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) ValidateSession(
	ctx context.Context,
	token string,
) (*models.Account, error) {
	digest := sha256.Sum256([]byte(token))
	return s.persister.LookupAccountBySessionDigest(ctx, digest[:])
}

func (s *Service) RevokeSession(ctx context.Context, token string) error {
	digest := sha256.Sum256([]byte(token))
	return s.persister.RevokeSession(ctx, digest[:])
}
