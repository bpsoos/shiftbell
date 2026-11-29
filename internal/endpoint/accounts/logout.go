package accounts

import (
	"errors"
	"net/http"

	"github.com/bpsoos/shiftbell/internal/endpoint/hypermedia"
	"github.com/bpsoos/shiftbell/internal/logging"
	"github.com/labstack/echo/v5"
)

func (h *Handler) Logout(ctx *echo.Context) error {
	request := ctx.Request()
	ctx.Response().Header().Set("Cache-Control", "no-store")
	if err := http.NewCrossOriginProtection().Check(request); err != nil {
		return ctx.NoContent(http.StatusForbidden)
	}
	if hypermedia.Negotiate(request) == hypermedia.RepresentationUnsupported {
		return hypermedia.NotAcceptable(ctx)
	}
	cookie, err := request.Cookie(SessionCookieName)
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		return ctx.NoContent(http.StatusBadRequest)
	}
	if cookie != nil {
		if err := h.service.RevokeSession(request.Context(), cookie.Value); err != nil {
			logging.Default().Error("revoke account session", "err", err)
			return ctx.NoContent(http.StatusInternalServerError)
		}
	}
	writeSessionCookie(ctx, "", -1)
	return sessionRedirect(ctx, "/login")
}
