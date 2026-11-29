package app

import (
	"github.com/bpsoos/shiftbell/internal/passwordhash"
	persistence "github.com/bpsoos/shiftbell/internal/persistence/accounts"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	"github.com/bpsoos/shiftbell/internal/service/passwordvalidation"
	"github.com/bpsoos/shiftbell/internal/service/usernamevalidation"
	"github.com/jmoiron/sqlx"
)

func NewAccountService(db *sqlx.DB) *accounts.Service {
	return accounts.NewService(&accounts.Deps{
		Persister: persistence.NewPersister(&persistence.Deps{Db: db}),
		UsernameValidator: usernamevalidation.New(
			usernamevalidation.Config{MaxLength: 200},
		),
		PasswordValidator: passwordvalidation.New(),
		PasswordHasher:    passwordhash.NewHasher(),
	})
}
