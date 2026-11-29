package accounts_test

import (
	"testing"

	"github.com/bpsoos/shiftbell/internal/endpoint/accounts"
	"github.com/labstack/echo/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAccounts(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Account Endpoint Suite")
}

func newApp() (*echo.Echo, *MockService, *MockView) {
	GinkgoHelper()
	service := NewMockService(GinkgoT())
	view := NewMockView(GinkgoT())
	h := accounts.NewHandler(&accounts.HandlerDeps{Service: service, View: view})
	app := echo.New()
	app.GET("/login", h.LoginForm)
	app.POST("/login", h.Login)
	app.POST("/logout", h.Logout)
	return app, service, view
}
