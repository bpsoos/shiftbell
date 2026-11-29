package accounts

import (
	"errors"
	"mime"
	"net/http"

	"github.com/bpsoos/shiftbell/internal/endpoint/hypermedia"
	"github.com/bpsoos/shiftbell/internal/logging"
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/labstack/echo/v5"
)

func (h *Handler) LoginForm(ctx *echo.Context) error {
	ctx.Response().Header().Set("Cache-Control", "no-store")
	if hypermedia.Negotiate(ctx.Request()) != hypermedia.RepresentationHTML {
		return hypermedia.NotAcceptable(ctx)
	}
	return hypermedia.HTML(ctx, http.StatusOK, h.view.LoginForm("", ""))
}

func (h *Handler) Login(ctx *echo.Context) error {
	request := ctx.Request()
	ctx.Response().Header().Set("Cache-Control", "no-store")
	if err := http.NewCrossOriginProtection().Check(request); err != nil {
		return ctx.NoContent(http.StatusForbidden)
	}
	if hypermedia.Negotiate(request) == hypermedia.RepresentationUnsupported {
		return hypermedia.NotAcceptable(ctx)
	}
	contentType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || contentType != echo.MIMEApplicationForm {
		return ctx.NoContent(http.StatusUnsupportedMediaType)
	}
	if err := request.ParseForm(); err != nil {
		return ctx.NoContent(http.StatusBadRequest)
	}
	username := request.PostForm.Get("username")
	token, err := h.service.IssueSession(
		request.Context(),
		username,
		request.PostForm.Get("password"),
	)
	if errors.Is(err, models.ErrInvalidCredentials) {
		if hypermedia.Accepts(request) {
			return hypermedia.NoContent(ctx, http.StatusUnauthorized)
		}
		return hypermedia.HTML(
			ctx,
			http.StatusUnauthorized,
			h.view.LoginForm(username, "Invalid username or password."),
		)
	}
	if err != nil {
		logging.Default().Error("issue account session", "err", err)
		return ctx.NoContent(http.StatusInternalServerError)
	}
	writeSessionCookie(ctx, token, 0)
	return sessionRedirect(ctx, "/chores")
}
