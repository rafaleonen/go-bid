package api

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/csrf"
	"github.com/rafaleonen/go-bid/internal/jsonutils"
)

func (api *Api) HandleGetCSRFtoken(w http.ResponseWriter, r *http.Request) {
	token := csrf.Token(r)
	jsonutils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"csrf_token": token,
	})
}

func (api *Api) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("auth check", "path", r.URL.Path, "cookie", r.Header.Get("Cookie"))

		if !api.Sessions.Exists(r.Context(), "AuthenticatedUserId") {
			jsonutils.EncodeJson(w, r, http.StatusUnauthorized, map[string]any{
				"error": "must be logged in",
			})

			return
		}

		next.ServeHTTP(w, r)
	})
}
