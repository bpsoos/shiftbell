package accounts_test

import (
	"context"
	"errors"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"
)

var _ = Describe("VerifyCredentials", func() {
	var validator *MockUsernameValidator
	var persister *MockPersister
	var hasher *MockPasswordHasher
	var service *accounts.Service

	BeforeEach(func() {
		validator = NewMockUsernameValidator(GinkgoT())
		persister = NewMockPersister(GinkgoT())
		hasher = NewMockPasswordHasher(GinkgoT())
		service = accounts.NewService(
			&accounts.Deps{
				UsernameValidator: validator,
				Persister:         persister,
				PasswordHasher:    hasher,
			},
		)
	})

	It("rejects an invalid username before lookup", func(ctx SpecContext) {
		validator.EXPECT().Validate("").Return("", errors.New("required"))
		_, err := service.VerifyCredentials(ctx, "", "password")
		Expect(err).To(Equal(models.ErrInvalidCredentials))
	})

	Context("with a canonical username", func() {
		BeforeEach(func() {
			validator.EXPECT().Validate("A\u0301lex").Return("Álex", nil)
		})

		DescribeTable(
			"handles lookup failures",
			func(ctx SpecContext, failure, expected error) {
				persister.EXPECT().LookupCredential(ctx, "Álex").Return(nil, failure)
				account, err := service.VerifyCredentials(ctx, "A\u0301lex", "password")
				Expect(account).To(BeNil())
				Expect(err).To(MatchError(expected))
			},
			Entry("unknown username", models.ErrNotFound, models.ErrInvalidCredentials),
			Entry("storage unavailable", context.Canceled, context.Canceled),
		)

		Context("with a stored credential", func() {
			BeforeEach(func() {
				persister.EXPECT().
					LookupCredential(mock.Anything, "Álex").
					Return(&models.Credential{Id: 7, PasswordHash: "stored"}, nil)
			})

			It("returns the account for an exact password match", func(ctx SpecContext) {
				hasher.EXPECT().Verify(" pass ", "stored").Return(true, nil)
				Expect(
					service.VerifyCredentials(ctx, "A\u0301lex", " pass "),
				).To(Equal(&models.Account{Id: 7, Username: "Álex"}))
			})

			It("rejects a password mismatch", func(ctx SpecContext) {
				hasher.EXPECT().Verify("wrong", "stored").Return(false, nil)
				_, err := service.VerifyCredentials(ctx, "A\u0301lex", "wrong")
				Expect(err).To(Equal(models.ErrInvalidCredentials))
			})

			It("preserves a verifier error", func(ctx SpecContext) {
				failure := errors.New("malformed hash")
				hasher.EXPECT().Verify("pass", "stored").Return(false, failure)
				_, err := service.VerifyCredentials(ctx, "A\u0301lex", "pass")
				Expect(err).To(MatchError(failure))
			})
		})
	})
})
