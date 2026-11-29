package accounts_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/a-h/templ"
	"github.com/bpsoos/shiftbell/internal/endpoint/accounts"
	"github.com/bpsoos/shiftbell/internal/endpoint/hypermedia"
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func loginRequest(ctx context.Context) *http.Request {
	req := httptest.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://example.org/login",
		strings.NewReader("username=Owner&password=+secret+"),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

var _ = Describe("Login", func() {
	It("renders the standalone form", func(ctx SpecContext) {
		app, _, view := newApp()
		view.EXPECT().LoginForm("", "").Return(templ.Raw("login form"))
		response := httptest.NewRecorder()
		app.ServeHTTP(
			response,
			httptest.NewRequestWithContext(ctx, http.MethodGet, "/login", nil),
		)
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(Equal("login form"))
		Expect(response.Header().Get("Cache-Control")).To(Equal("no-store"))
	})

	DescribeTable(
		"issues a session cookie and redirects",
		func(ctx SpecContext, hx, header string, status int) {
			app, service, _ := newApp()
			service.EXPECT().
				IssueSession(ctx, "Owner", " secret ").
				Return("session-token", nil)
			req := loginRequest(ctx)
			req.Header.Set("HX-Request", hx)
			response := httptest.NewRecorder()
			app.ServeHTTP(response, req)
			Expect(response.Code).To(Equal(status))
			Expect(response.Header().Get(header)).To(Equal("/chores"))
			cookies := response.Result().Cookies()
			Expect(cookies).To(HaveLen(1))
			Expect(cookies[0].Name).To(Equal(accounts.SessionCookieName))
			Expect(cookies[0].Value).To(Equal("session-token"))
			Expect(cookies[0].Path).To(Equal("/"))
			Expect(cookies[0].HttpOnly).To(BeTrue())
			Expect(cookies[0].Secure).To(BeTrue())
			Expect(cookies[0].SameSite).To(Equal(http.SameSiteLaxMode))
		},
		Entry("browser", "", "Location", http.StatusSeeOther),
		Entry("HTMX", "true", "HX-Redirect", http.StatusOK),
	)

	It("accepts the same form from an API client", func(ctx SpecContext) {
		app, service, _ := newApp()
		service.EXPECT().IssueSession(ctx, "Owner", " secret ").Return("token", nil)
		req := loginRequest(ctx)
		req.Header.Set("Accept", hypermedia.MediaType)
		response := httptest.NewRecorder()
		app.ServeHTTP(response, req)
		Expect(response.Code).To(Equal(http.StatusNoContent))
		Expect(response.Result().Cookies()).To(HaveLen(1))
	})

	It("shows a generic error without issuing a cookie", func(ctx SpecContext) {
		app, service, view := newApp()
		service.EXPECT().
			IssueSession(ctx, "Owner", " secret ").
			Return("", models.ErrInvalidCredentials)
		view.EXPECT().
			LoginForm("Owner", "Invalid username or password.").
			Return(templ.Raw("invalid"))
		response := httptest.NewRecorder()
		app.ServeHTTP(response, loginRequest(ctx))
		Expect(response.Code).To(Equal(http.StatusUnauthorized))
		Expect(response.Body.String()).To(Equal("invalid"))
		Expect(response.Result().Cookies()).To(BeEmpty())
	})

	It(
		"reports a session storage failure without issuing a cookie",
		func(ctx SpecContext) {
			app, service, _ := newApp()
			service.EXPECT().
				IssueSession(ctx, "Owner", " secret ").
				Return("", errors.New("storage failure"))
			response := httptest.NewRecorder()
			app.ServeHTTP(response, loginRequest(ctx))
			Expect(response.Code).To(Equal(http.StatusInternalServerError))
			Expect(response.Result().Cookies()).To(BeEmpty())
		},
	)

	It("rejects a cross-origin form submission", func(ctx SpecContext) {
		app, _, _ := newApp()
		req := loginRequest(ctx)
		req.Header.Set("Origin", "https://other.example.org")
		response := httptest.NewRecorder()
		app.ServeHTTP(response, req)
		Expect(response.Code).To(Equal(http.StatusForbidden))
		Expect(response.Result().Cookies()).To(BeEmpty())
	})
})
