package accounts_test

import (
	"errors"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/models/validation"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Delete", func() {
	var persister *MockPersister
	var validator *MockUsernameValidator
	var service *accounts.Service

	BeforeEach(func() {
		persister = NewMockPersister(GinkgoT())
		validator = NewMockUsernameValidator(GinkgoT())
		service = accounts.NewService(&accounts.Deps{
			Persister:         persister,
			UsernameValidator: validator,
		})
	})

	It("deletes by canonical username", func(ctx SpecContext) {
		validator.EXPECT().Validate("A\u0301lex").Return("Álex", nil).Once()
		persister.EXPECT().Delete(ctx, "Álex").Return(nil).Once()

		Expect(service.Delete(ctx, "A\u0301lex")).To(Succeed())
	})

	It("preserves the validation reason without deleting", func(ctx SpecContext) {
		validator.EXPECT().Validate("").Return("", validation.ErrRequired).Once()

		err := service.Delete(ctx, "")
		Expect(err).To(MatchError(validation.ErrInvalidUsername))
		Expect(err).To(MatchError(validation.ErrRequired))
	})

	DescribeTable("preserves persistence errors", func(ctx SpecContext, failure error) {
		validator.EXPECT().Validate("Owner").Return("Owner", nil).Once()
		persister.EXPECT().Delete(ctx, "Owner").Return(failure).Once()

		Expect(service.Delete(ctx, "Owner")).To(MatchError(failure))
	},
		Entry("missing account", models.ErrNotFound),
		Entry("storage error", errors.New("storage unavailable")),
	)
})
