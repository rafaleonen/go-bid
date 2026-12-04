package api

import (
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/rafaleonen/go-bid/internal/service"
)

type Api struct {
	Router         *chi.Mux
	UserService    service.UserService
	ProductService service.ProductService
	Sessions       *scs.SessionManager
}
