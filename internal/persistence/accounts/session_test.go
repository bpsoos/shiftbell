package accounts_test

import (
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/persistence/accounts"
	"github.com/bpsoos/shiftbell/internal/testsupport/sqlitetest"
	"github.com/jmoiron/sqlx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Account sessions", func() {
	var db *sqlx.DB
	var p *accounts.Persister
	var account *models.Account
	var verified *models.Credential
	first, second := []byte("first digest"), []byte("second digest")

	BeforeEach(func(ctx SpecContext) {
		db = sqlitetest.NewMigratedDB()
		p = accounts.NewPersister(&accounts.Deps{Db: db})
		var err error
		account, err = p.Create(
			ctx,
			&models.CreateValues{Username: "Owner", PasswordHash: "hash"},
		)
		Expect(err).NotTo(HaveOccurred())
		verified, err = p.LookupCredential(ctx, "Owner")
		Expect(err).NotTo(HaveOccurred())
		Expect(p.CreateSession(ctx, verified, first, 3600)).To(Succeed())
		Expect(p.CreateSession(ctx, verified, second, 3600)).To(Succeed())
	})

	It("revokes one session idempotently", func(ctx SpecContext) {
		Expect(p.RevokeSession(ctx, first)).To(Succeed())
		Expect(p.RevokeSession(ctx, first)).To(Succeed())
		_, err := p.LookupAccountBySessionDigest(ctx, first)
		Expect(err).To(MatchError(models.ErrInvalidSession))
		Expect(p.LookupAccountBySessionDigest(ctx, second)).To(Equal(account))
	})

	It("rejects expired sessions and prunes them on issuance", func(ctx SpecContext) {
		_, err := db.ExecContext(
			ctx,
			`UPDATE account_sessions SET expires_at = unixepoch() WHERE token_digest = ?`,
			first,
		)
		Expect(err).NotTo(HaveOccurred())
		_, err = p.LookupAccountBySessionDigest(ctx, first)
		Expect(err).To(MatchError(models.ErrInvalidSession))
		Expect(p.CreateSession(ctx, verified, []byte("third digest"), 3600)).To(Succeed())
		var count int
		Expect(
			db.GetContext(
				ctx,
				&count,
				`SELECT count(*) FROM account_sessions WHERE token_digest = ?`,
				first,
			),
		).To(Succeed())
		Expect(count).To(BeZero())
	})

	It(
		"revokes every session on password rotation and rejects a stale verification",
		func(ctx SpecContext) {
			Expect(p.UpdatePasswordHash(ctx, "Owner", "new hash")).To(Succeed())
			for _, digest := range [][]byte{first, second} {
				_, err := p.LookupAccountBySessionDigest(ctx, digest)
				Expect(err).To(MatchError(models.ErrInvalidSession))
			}
			Expect(
				p.CreateSession(ctx, verified, first, 3600),
			).To(MatchError(models.ErrInvalidCredentials))
			current, err := p.LookupCredential(ctx, "Owner")
			Expect(err).NotTo(HaveOccurred())
			Expect(p.CreateSession(ctx, current, first, 3600)).To(Succeed())
		},
	)

	It(
		"cannot reuse sessions or verified credentials after deletion and recreation",
		func(ctx SpecContext) {
			Expect(p.Delete(ctx, "Owner")).To(Succeed())
			_, err := p.Create(
				ctx,
				&models.CreateValues{
					Username:     "Owner",
					PasswordHash: verified.PasswordHash,
				},
			)
			Expect(err).NotTo(HaveOccurred())
			_, err = p.LookupAccountBySessionDigest(ctx, first)
			Expect(err).To(MatchError(models.ErrInvalidSession))
			Expect(
				p.CreateSession(ctx, verified, first, 3600),
			).To(MatchError(models.ErrInvalidCredentials))
			var count int
			Expect(
				db.GetContext(ctx, &count, `SELECT count(*) FROM account_sessions`),
			).To(Succeed())
			Expect(count).To(BeZero())
		},
	)
})
