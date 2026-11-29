package accounts

import "errors"

var (
	ErrAlreadyExists      = errors.New("an account already exists")
	ErrNotFound           = errors.New("account not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidSession     = errors.New("invalid session")
)

type Account struct {
	Id       int    `db:"id"`
	Username string `db:"username"`
}

type Credential struct {
	Id           int    `db:"id"`
	PasswordHash string `db:"password_hash"`
}

type CreateParams struct {
	Username string
	Password string
}

type CreateValues struct {
	Username     string
	PasswordHash string
}
