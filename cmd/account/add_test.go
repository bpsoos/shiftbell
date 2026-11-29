package account_test

import (
	"path/filepath"
	"testing"

	"github.com/bpsoos/shiftbell/cmd/account"
	"github.com/bpsoos/shiftbell/internal/app"
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAccountCommand(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Account Command Suite")
}

var _ = Describe("account add", func() {
	It(
		"succeeds for the existing username without reading a password or revoking sessions",
		func(ctx SpecContext) {
			path := filepath.Join(GinkgoT().TempDir(), "app.db")
			GinkgoT().Setenv("DATABASE_FILEPATH", path)
			GinkgoT().Setenv("ACCOUNT_PASSWORD", "original test password")
			Expect(
				account.Command().Run(ctx, []string{"account", "add", "Álex"}),
			).To(Succeed())

			db, err := app.OpenDatabase(path)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(db.Close)
			service := app.NewAccountService(db)
			token, err := service.IssueSession(ctx, "Álex", "original test password")
			Expect(err).NotTo(HaveOccurred())

			GinkgoT().Setenv("ACCOUNT_PASSWORD", "")
			Expect(
				account.Command().Run(ctx, []string{"account", "add", "A\u0301lex"}),
			).To(Succeed())
			Expect(service.ValidateSession(ctx, token)).NotTo(BeNil())
			Expect(
				service.VerifyCredentials(ctx, "Álex", "original test password"),
			).NotTo(BeNil())
		},
	)

	It(
		"reports a conflict if the existing account has a different username",
		func(ctx SpecContext) {
			GinkgoT().Setenv("DATABASE_FILEPATH", filepath.Join(GinkgoT().TempDir(), "app.db"))
			GinkgoT().Setenv("ACCOUNT_PASSWORD", "original test password")
			Expect(
				account.Command().Run(ctx, []string{"account", "add", "Owner"}),
			).To(Succeed())
			Expect(
				account.Command().Run(ctx, []string{"account", "add", "Other"}),
			).To(MatchError(models.ErrAlreadyExists))
		},
	)
})
