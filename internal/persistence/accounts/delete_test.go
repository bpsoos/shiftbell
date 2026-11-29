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

var _ = Describe("Delete", func() {
	var db *sqlx.DB
	var persister *accounts.Persister
	var account *models.Account

	BeforeEach(func(ctx SpecContext) {
		db = sqlitetest.NewMigratedDB()
		persister = accounts.NewPersister(&accounts.Deps{Db: db})
		var err error
		account, err = persister.Create(ctx, &models.CreateValues{
			Username: "O'Connor", PasswordHash: "original hash",
		})
		Expect(err).NotTo(HaveOccurred())
	})

	It(
		"removes only the account and preserves assigned chores and history",
		func(ctx SpecContext) {
			_, err := db.ExecContext(ctx, `
			INSERT INTO profiles (id, name, name_key) VALUES (1, 'Alex', 'alex');
			INSERT INTO chore_templates (id, name) VALUES (1, 'Water plants');
			INSERT INTO schedules (id, name, chore_template_id, interval_days)
			VALUES (1, 'Weekly watering', 1, 7);
			INSERT INTO chores
				(id, name, chore_template_id, schedule_id, owner_profile_id, is_complete, completed_on)
			VALUES (1, 'Last watering', 1, 1, 1, 1, '2026-11-22'),
			       (2, 'Next watering', 1, 1, 1, 0, NULL)`)
			Expect(err).NotTo(HaveOccurred())

			Expect(persister.Delete(ctx, account.Username)).To(Succeed())
			Expect(
				persister.Delete(ctx, account.Username),
			).To(MatchError(models.ErrNotFound))

			type chore struct {
				Name        string
				Owner       string
				Schedule    string
				Template    string
				Complete    bool
				CompletedOn string `db:"completed_on"`
			}
			var chores []chore
			Expect(db.SelectContext(ctx, &chores, `
			SELECT c.name, p.name AS owner, s.name AS schedule, t.name AS template,
			       c.is_complete AS complete, coalesce(date(c.completed_on), '') AS completed_on
			FROM chores c
			JOIN profiles p ON p.id = c.owner_profile_id
			JOIN schedules s ON s.id = c.schedule_id
			JOIN chore_templates t ON t.id = c.chore_template_id
			ORDER BY c.id`)).To(Succeed())
			Expect(chores).To(Equal([]chore{
				{
					Name:        "Last watering",
					Owner:       "Alex",
					Schedule:    "Weekly watering",
					Template:    "Water plants",
					Complete:    true,
					CompletedOn: "2026-11-22",
				},
				{
					Name:     "Next watering",
					Owner:    "Alex",
					Schedule: "Weekly watering",
					Template: "Water plants",
				},
			}))

			replacement, err := persister.Create(ctx, &models.CreateValues{
				Username: account.Username, PasswordHash: "new hash",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(replacement.Id).NotTo(Equal(account.Id))
		},
	)

	DescribeTable(
		"leaves credentials intact for a nonmatching username",
		func(ctx SpecContext, username string) {
			Expect(persister.Delete(ctx, username)).To(MatchError(models.ErrNotFound))

			var hash string
			Expect(db.GetContext(ctx, &hash,
				`SELECT password_hash FROM accounts WHERE id = ? AND username = ?`,
				account.Id, account.Username,
			)).To(Succeed())
			Expect(hash).To(Equal("original hash"))
		},
		Entry("unknown username", "Other"),
		Entry("different case", "o'connor"),
	)

	It("preserves cancellation and leaves the account intact", func(ctx SpecContext) {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		Expect(
			persister.Delete(cancelled, account.Username),
		).To(MatchError(context.Canceled))
		Expect(persister.Delete(ctx, account.Username)).To(Succeed())
	})
})
