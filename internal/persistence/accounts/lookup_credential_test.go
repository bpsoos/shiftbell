package accounts_test

import (
	"context"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/persistence/accounts"
	"github.com/bpsoos/shiftbell/internal/testsupport/sqlitetest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("LookupCredential", func() {
	var persister *accounts.Persister

	BeforeEach(func() {
		persister = accounts.NewPersister(&accounts.Deps{Db: sqlitetest.NewMigratedDB()})
	})

	It("reads credentials only for the exact stored username", func(ctx SpecContext) {
		created, err := persister.Create(
			ctx,
			&models.CreateValues{Username: "Owner", PasswordHash: "stored"},
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(
			persister.LookupCredential(ctx, "Owner"),
		).To(Equal(&models.Credential{Id: created.Id, PasswordHash: "stored"}))
		_, err = persister.LookupCredential(ctx, "owner")
		Expect(err).To(MatchError(models.ErrNotFound))
	})

	It("propagates a cancelled query", func(ctx SpecContext) {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		_, err := persister.LookupCredential(cancelled, "Owner")
		Expect(err).To(MatchError(context.Canceled))
	})
})
