package accounts

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
	"github.com/bpsoos/shiftbell/internal/endpoint/hypermedia"
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/labstack/echo/v5"
)

const SessionCookieName = "shiftbell_session"

type Service interface {
	ValidateSession(ctx context.Context, token string) (*models.Account, error)
	IssueSession(ctx context.Context, username, password string) (string, error)
	RevokeSession(ctx context.Context, token string) error
}

type View interface {
	LoginForm(username, message string) templ.Component
}

type HandlerDeps struct {
	Service Service
	View    View
}

type Handler struct {
	service Service
	view    View
}

func NewHandler(deps *HandlerDeps) *Handler {
	return &Handler{service: deps.Service, view: deps.View}
}

func writeSessionCookie(ctx *echo.Context, token string, maxAge int) {
	ctx.SetCookie(&http.Cookie{
		Name: SessionCookieName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: ctx.Request().TLS != nil || ctx.Scheme() == "https",
	})
}

func sessionRedirect(ctx *echo.Context, location string) error {
	if hypermedia.Accepts(ctx.Request()) {
		return hypermedia.NoContent(ctx, http.StatusNoContent)
	}
	return hypermedia.HTMLRedirect(ctx, http.StatusSeeOther, location)
}
