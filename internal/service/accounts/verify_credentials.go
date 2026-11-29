package accounts

import (
	"context"
	"errors"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

func (s *Service) VerifyCredentials(
	ctx context.Context,
	username, password string,
) (*models.Account, error) {
	credential, canonical, err := s.verifyCredentials(ctx, username, password)
	if err != nil {
		return nil, err
	}
	return &models.Account{Id: credential.Id, Username: canonical}, nil
}

func (s *Service) verifyCredentials(
	ctx context.Context,
	username, password string,
) (*models.Credential, string, error) {
	canonical, err := s.validateUsername(username)
	if err != nil {
		return nil, "", models.ErrInvalidCredentials
	}
	credential, err := s.persister.LookupCredential(ctx, canonical)
	if errors.Is(err, models.ErrNotFound) {
		return nil, "", models.ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", fmt.Errorf("verify account credentials: %w", err)
	}
	match, err := s.passwordHasher.Verify(password, credential.PasswordHash)
	if err != nil {
		return nil, "", fmt.Errorf("verify account password: %w", err)
	}
	if !match {
		return nil, "", models.ErrInvalidCredentials
	}
	return credential, canonical, nil
}
