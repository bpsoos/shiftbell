package accounts

import (
	"context"
	"fmt"
)

func (s *Service) ChangePassword(
	ctx context.Context,
	username, newPassword string,
) error {
	canonicalUsername, err := s.validateUsername(username)
	if err != nil {
		return err
	}
	passwordHash, err := s.hashNewPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.persister.UpdatePasswordHash(
		ctx,
		canonicalUsername,
		passwordHash,
	); err != nil {
		return fmt.Errorf("change account password: %w", err)
	}
	return nil
}
