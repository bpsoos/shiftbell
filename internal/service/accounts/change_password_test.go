package accounts_test

import (
	"errors"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/models/validation"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ChangePassword", func() {
	var persister *MockPersister
	var usernameValidator *MockUsernameValidator
	var passwordValidator *MockPasswordValidator
	var hasher *MockPasswordHasher
	var service *accounts.Service

	BeforeEach(func() {
		persister = NewMockPersister(GinkgoT())
		usernameValidator = NewMockUsernameValidator(GinkgoT())
		passwordValidator = NewMockPasswordValidator(GinkgoT())
		hasher = NewMockPasswordHasher(GinkgoT())
		service = accounts.NewService(&accounts.Deps{
			Persister:         persister,
			UsernameValidator: usernameValidator,
			PasswordValidator: passwordValidator,
			PasswordHasher:    hasher,
		})
	})

	It(
		"updates the canonical username with a fresh hash of the exact password",
		func(ctx SpecContext) {
			const password = " a new pa\u0301ssphrase\t "
			usernameValidator.EXPECT().Validate("A\u0301lex").Return("Álex", nil).Once()
			passwordValidator.EXPECT().Validate(password).Return(nil).Once()
			hasher.EXPECT().Hash(password).Return("new encoded hash", nil).Once()
			persister.EXPECT().
				UpdatePasswordHash(ctx, "Álex", "new encoded hash").
				Return(nil).
				Once()

			Expect(service.ChangePassword(ctx, "A\u0301lex", password)).To(Succeed())
		},
	)

	It("rejects invalid usernames before processing the password", func(ctx SpecContext) {
		usernameValidator.EXPECT().Validate("").Return("", validation.ErrRequired).Once()

		err := service.ChangePassword(ctx, "", "a new passphrase")
		Expect(err).To(MatchError(validation.ErrInvalidUsername))
		Expect(err).To(MatchError(validation.ErrRequired))
	})

	It("rejects invalid passwords before hashing or updating", func(ctx SpecContext) {
		usernameValidator.EXPECT().Validate("Owner").Return("Owner", nil).Once()
		passwordValidator.EXPECT().Validate("short").Return(validation.ErrTooShort).Once()

		err := service.ChangePassword(ctx, "Owner", "short")
		Expect(err).To(MatchError(validation.ErrInvalidPassword))
		Expect(err).To(MatchError(validation.ErrTooShort))
	})

	It("preserves hashing errors without updating credentials", func(ctx SpecContext) {
		const password = "a new passphrase"
		failure := errors.New("hashing failed")
		usernameValidator.EXPECT().Validate("Owner").Return("Owner", nil).Once()
		passwordValidator.EXPECT().Validate(password).Return(nil).Once()
		hasher.EXPECT().Hash(password).Return("", failure).Once()

		Expect(service.ChangePassword(ctx, "Owner", password)).To(MatchError(failure))
	})

	DescribeTable("preserves persistence errors", func(ctx SpecContext, failure error) {
		const password = "a new passphrase"
		usernameValidator.EXPECT().Validate("Owner").Return("Owner", nil).Once()
		passwordValidator.EXPECT().Validate(password).Return(nil).Once()
		hasher.EXPECT().Hash(password).Return("new encoded hash", nil).Once()
		persister.EXPECT().
			UpdatePasswordHash(ctx, "Owner", "new encoded hash").
			Return(failure).
			Once()

		Expect(service.ChangePassword(ctx, "Owner", password)).To(MatchError(failure))
	},
		Entry("account not found", models.ErrNotFound),
		Entry("database failure", errors.New("database unavailable")),
	)
})
