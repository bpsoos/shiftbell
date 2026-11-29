package accounts

import (
	"context"
	"errors"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
)

func (s *Service) Exists(ctx context.Context, username string) (bool, error) {
	canonical, err := s.validateUsername(username)
	if err != nil {
		return false, err
	}
	_, err = s.persister.LookupCredential(ctx, canonical)
	if errors.Is(err, models.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check account existence: %w", err)
	}
	return true, nil
}
