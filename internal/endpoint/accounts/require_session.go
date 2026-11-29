package accounts

import (
	"errors"
	"net/http"

	"github.com/bpsoos/shiftbell/internal/endpoint/hypermedia"
	"github.com/bpsoos/shiftbell/internal/logging"
	models "github.com/bpsoos/shiftbell/internal/models/accounts"
	"github.com/labstack/echo/v5"
)

func (h *Handler) RequireSession(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		request := ctx.Request()
		ctx.Response().Header().Set("Cache-Control", "private, no-store")
		cookie, err := request.Cookie(SessionCookieName)
		if err == nil && cookie.Value != "" {
			_, err = h.service.ValidateSession(request.Context(), cookie.Value)
			if err == nil {
				if err := http.NewCrossOriginProtection().Check(request); err != nil {
					return ctx.NoContent(http.StatusForbidden)
				}
				ctx.SetRequest(request.WithContext(models.WithSession(request.Context())))
				return next(ctx)
			}
			if !errors.Is(err, models.ErrInvalidSession) {
				logging.Default().Error("validate account session", "err", err)
				return ctx.NoContent(http.StatusInternalServerError)
			}
		}
		if hypermedia.Negotiate(request) != hypermedia.RepresentationHTML {
			return hypermedia.NoContent(ctx, http.StatusUnauthorized)
		}
		return hypermedia.HTMLRedirect(ctx, http.StatusSeeOther, "/login")
	}
}
