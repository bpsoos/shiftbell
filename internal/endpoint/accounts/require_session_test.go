package accounts_test

import (
	"errors"
	"net/http"
	"net/http/httptest"

	"github.com/bpsoos/shiftbell/internal/endpoint/accounts"
	"github.com/bpsoos/shiftbell/internal/endpoint/hypermedia"
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/labstack/echo/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RequireSession", func() {
	var app *echo.Echo
	var service *MockService
	var req *http.Request
	var res *httptest.ResponseRecorder

	BeforeEach(func() {
		service = NewMockService(GinkgoT())
		handler := accounts.NewHandler(&accounts.HandlerDeps{Service: service})
		app = echo.New()
		app.POST("/protected", func(ctx *echo.Context) error {
			Expect(models.HasSession(ctx.Request().Context())).To(BeTrue())
			return ctx.String(http.StatusOK, "protected")
		}, handler.RequireSession)
		req = httptest.NewRequest(http.MethodPost, "/protected", nil)
		res = httptest.NewRecorder()
	})

	DescribeTable(
		"blocks anonymous requests before dispatch",
		func(accept, hx string, status int, redirectHeader string) {
			req.Header.Set("Accept", accept)
			req.Header.Set("HX-Request", hx)
			app.ServeHTTP(res, req)
			Expect(res.Code).To(Equal(status))
			Expect(res.Header().Get(redirectHeader)).To(Equal("/login"))
			Expect(res.Body.String()).NotTo(ContainSubstring("protected"))
		},
		Entry("browser", "text/html", "", 303, "Location"),
		Entry("HTMX", "text/html", "true", 200, "HX-Redirect"),
	)

	It("returns unauthorized to a JSON client with a revoked session", func() {
		req.Header.Set("Accept", hypermedia.MediaType)
		req.AddCookie(&http.Cookie{Name: accounts.SessionCookieName, Value: "revoked"})
		service.EXPECT().
			ValidateSession(req.Context(), "revoked").
			Return(nil, models.ErrInvalidSession)
		app.ServeHTTP(res, req)
		Expect(res.Code).To(Equal(http.StatusUnauthorized))
		Expect(res.Body.String()).To(BeEmpty())
	})

	It("fails closed on storage errors", func() {
		req.AddCookie(&http.Cookie{Name: accounts.SessionCookieName, Value: "token"})
		service.EXPECT().
			ValidateSession(req.Context(), "token").
			Return(nil, errors.New("storage unavailable"))
		app.ServeHTTP(res, req)
		Expect(res.Code).To(Equal(http.StatusInternalServerError))
		Expect(res.Body.String()).To(BeEmpty())
	})

	It("forwards a request with a valid session", func() {
		req.AddCookie(&http.Cookie{Name: accounts.SessionCookieName, Value: "valid"})
		service.EXPECT().
			ValidateSession(req.Context(), "valid").
			Return(&models.Account{Id: 1}, nil)
		app.ServeHTTP(res, req)
		Expect(res.Code).To(Equal(http.StatusOK))
		Expect(res.Body.String()).To(Equal("protected"))
	})
})
