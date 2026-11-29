package accounts_test

import (
	"errors"
	"net/http"
	"net/http/httptest"

	"github.com/bpsoos/shiftbell/internal/endpoint/accounts"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Logout", func() {
	It("revokes the presented token and clears its cookie", func(ctx SpecContext) {
		app, service, _ := newApp()
		service.EXPECT().RevokeSession(ctx, "token").Return(nil)
		req := httptest.NewRequestWithContext(
			ctx,
			http.MethodPost,
			"https://example.org/logout",
			nil,
		)
		req.AddCookie(&http.Cookie{Name: accounts.SessionCookieName, Value: "token"})
		response := httptest.NewRecorder()
		app.ServeHTTP(response, req)
		Expect(response.Code).To(Equal(http.StatusSeeOther))
		Expect(response.Header().Get("Location")).To(Equal("/login"))
		cookies := response.Result().Cookies()
		Expect(cookies).To(HaveLen(1))
		Expect(cookies[0].Name).To(Equal(accounts.SessionCookieName))
		Expect(cookies[0].Path).To(Equal("/"))
		Expect(cookies[0].Value).To(BeEmpty())
		Expect(cookies[0].MaxAge).To(Equal(-1))
	})

	It("returns to login when already signed out", func(ctx SpecContext) {
		app, _, _ := newApp()
		response := httptest.NewRecorder()
		app.ServeHTTP(
			response,
			httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil),
		)
		Expect(response.Code).To(Equal(http.StatusSeeOther))
		Expect(response.Header().Get("Location")).To(Equal("/login"))
	})

	It(
		"keeps the cookie when revocation fails so logout can be retried",
		func(ctx SpecContext) {
			app, service, _ := newApp()
			service.EXPECT().
				RevokeSession(ctx, "token").
				Return(errors.New("storage failure"))
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/logout", nil)
			req.AddCookie(&http.Cookie{Name: accounts.SessionCookieName, Value: "token"})
			response := httptest.NewRecorder()
			app.ServeHTTP(response, req)
			Expect(response.Code).To(Equal(http.StatusInternalServerError))
			Expect(response.Result().Cookies()).To(BeEmpty())
		},
	)
})
