package accounts_test

import (
	"context"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/persistence/accounts"
	"github.com/bpsoos/shiftbell/internal/testsupport/sqlitetest"
	"github.com/jmoiron/sqlx"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("UpdatePasswordHash", func() {
	var db *sqlx.DB
	var persister *accounts.Persister

	BeforeEach(func() {
		db = sqlitetest.NewMigratedDB()
		persister = accounts.NewPersister(&accounts.Deps{Db: db})
	})

	It("returns not found without creating an account", func(ctx SpecContext) {
		err := persister.UpdatePasswordHash(ctx, "Owner", "new hash")
		Expect(err).To(MatchError(models.ErrNotFound))

		var count int
		Expect(db.GetContext(ctx, &count, `SELECT count(*) FROM accounts`)).To(Succeed())
		Expect(count).To(BeZero())
	})

	When("an account exists", func() {
		var account *models.Account

		BeforeEach(func(ctx SpecContext) {
			var err error
			account, err = persister.Create(ctx, &models.CreateValues{
				Username:     "O'Connor",
				PasswordHash: "original hash",
			})
			Expect(err).NotTo(HaveOccurred())
		})

		storedHash := func(ctx context.Context) string {
			GinkgoHelper()
			var hash string
			Expect(db.GetContext(ctx, &hash,
				`SELECT password_hash FROM accounts WHERE id = ? AND username = ?`,
				account.Id, account.Username,
			)).To(Succeed())
			return hash
		}

		It(
			"changes only the hash, preserving the account's identity",
			func(ctx SpecContext) {
				const hash = "$argon2id$v=19$m=65536,t=3,p=1$c2FsdA$aGFzaA"
				Expect(
					persister.UpdatePasswordHash(ctx, account.Username, hash),
				).To(Succeed())
				Expect(storedHash(ctx)).To(Equal(hash))
			},
		)

		DescribeTable(
			"leaves credentials intact for a nonmatching username",
			func(ctx SpecContext, username string) {
				err := persister.UpdatePasswordHash(ctx, username, "new hash")
				Expect(err).To(MatchError(models.ErrNotFound))
				Expect(storedHash(ctx)).To(Equal("original hash"))
			},
			Entry("different username", "Another"),
			Entry("different case", "o'connor"),
		)

		It("preserves cancellation and the original hash", func(ctx SpecContext) {
			cancelled, cancel := context.WithCancel(ctx)
			cancel()

			err := persister.UpdatePasswordHash(cancelled, account.Username, "new hash")
			Expect(err).To(MatchError(context.Canceled))
			Expect(storedHash(ctx)).To(Equal("original hash"))
		})
	})
})
