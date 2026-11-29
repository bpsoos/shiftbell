package accounts_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"

	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/bpsoos/shiftbell/internal/service/accounts"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"
)

var _ = Describe("Account sessions", func() {
	var p *MockPersister
	var service *accounts.Service
	var hasher *MockPasswordHasher
	var credential *models.Credential

	BeforeEach(func() {
		p = NewMockPersister(GinkgoT())
		validator := NewMockUsernameValidator(GinkgoT())
		hasher = NewMockPasswordHasher(GinkgoT())
		service = accounts.NewService(
			&accounts.Deps{
				UsernameValidator: validator,
				PasswordHasher:    hasher,
				Persister:         p,
			},
		)
		credential = &models.Credential{Id: 1, PasswordHash: "hash"}
		validator.EXPECT().Validate("Owner").Return("Owner", nil)
		p.EXPECT().LookupCredential(mock.Anything, "Owner").Return(credential, nil)
	})

	It(
		"stores, validates and revokes using only the token digest",
		func(ctx SpecContext) {
			hasher.EXPECT().Verify("password", "hash").Return(true, nil)
			var stored []byte
			p.EXPECT().CreateSession(ctx, credential, mock.Anything, int64(604800)).
				RunAndReturn(func(_ context.Context, _ *models.Credential, digest []byte, _ int64) error {
					stored = digest
					return nil
				})
			token, err := service.IssueSession(ctx, "Owner", "password")
			Expect(err).NotTo(HaveOccurred())
			Expect(base64.RawURLEncoding.DecodeString(token)).To(HaveLen(32))
			digest := sha256.Sum256([]byte(token))
			Expect(stored).To(Equal(digest[:]))
			account := &models.Account{Id: 1, Username: "Owner"}
			p.EXPECT().LookupAccountBySessionDigest(ctx, stored).Return(account, nil)
			Expect(service.ValidateSession(ctx, token)).To(Equal(account))
			p.EXPECT().RevokeSession(ctx, stored).Return(nil)
			Expect(service.RevokeSession(ctx, token)).To(Succeed())
		},
	)

	It("does not issue a token for an incorrect password", func(ctx SpecContext) {
		hasher.EXPECT().Verify("wrong", "hash").Return(false, nil)
		token, err := service.IssueSession(ctx, "Owner", "wrong")
		Expect(err).To(MatchError(models.ErrInvalidCredentials))
		Expect(token).To(BeEmpty())
	})

	It(
		"does not return a token if the verified credential is stale",
		func(ctx SpecContext) {
			hasher.EXPECT().Verify("password", "hash").Return(true, nil)
			p.EXPECT().
				CreateSession(ctx, credential, mock.Anything, int64(604800)).
				Return(models.ErrInvalidCredentials)
			token, err := service.IssueSession(ctx, "Owner", "password")
			Expect(err).To(MatchError(models.ErrInvalidCredentials))
			Expect(token).To(BeEmpty())
		},
	)
})
