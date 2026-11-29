package accounts

import (
	"context"
	"fmt"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/models/validation"
)

type Persister interface {
	CreateSession(
		ctx context.Context,
		credential *models.Credential,
		digest []byte,
		lifetimeSeconds int64,
	) error
	LookupAccountBySessionDigest(
		ctx context.Context,
		digest []byte,
	) (*models.Account, error)
	RevokeSession(ctx context.Context, digest []byte) error
	LookupCredential(ctx context.Context, username string) (*models.Credential, error)
	Create(context.Context, *models.CreateValues) (*models.Account, error)
	Delete(ctx context.Context, username string) error
	UpdatePasswordHash(ctx context.Context, username, passwordHash string) error
}

type UsernameValidator interface {
	Validate(string) (string, error)
}

type PasswordHasher interface {
	Verify(password, encoded string) (bool, error)
	Hash(string) (string, error)
}

type PasswordValidator interface {
	Validate(string) error
}

type Deps struct {
	Persister         Persister
	UsernameValidator UsernameValidator
	PasswordValidator PasswordValidator
	PasswordHasher    PasswordHasher
}

type Service struct {
	persister         Persister
	usernameValidator UsernameValidator
	passwordValidator PasswordValidator
	passwordHasher    PasswordHasher
}

func NewService(deps *Deps) *Service {
	return &Service{
		persister:         deps.Persister,
		usernameValidator: deps.UsernameValidator,
		passwordValidator: deps.PasswordValidator,
		passwordHasher:    deps.PasswordHasher,
	}
}

func (s *Service) validateUsername(username string) (string, error) {
	canonical, err := s.usernameValidator.Validate(username)
	if err != nil {
		return "", fmt.Errorf("%w: %w", validation.ErrInvalidUsername, err)
	}
	return canonical, nil
}

func (s *Service) hashNewPassword(password string) (string, error) {
	if err := s.passwordValidator.Validate(password); err != nil {
		return "", fmt.Errorf("%w: %w", validation.ErrInvalidPassword, err)
	}
	hash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return "", fmt.Errorf("hash account password: %w", err)
	}
	return hash, nil
}
