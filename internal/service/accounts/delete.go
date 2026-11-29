package accounts

import (
	"context"
	"fmt"
)

func (s *Service) Delete(ctx context.Context, username string) error {
	canonicalUsername, err := s.validateUsername(username)
	if err != nil {
		return err
	}
	if err := s.persister.Delete(ctx, canonicalUsername); err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	return nil
}
