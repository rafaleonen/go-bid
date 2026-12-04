package api

import (
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"github.com/rafaleonen/go-bid/internal/service"
)

type Api struct {
	Router         *chi.Mux
	UserService    service.UserService
	ProductService service.ProductService
	Sessions       *scs.SessionManager
	WsUpgrader     websocket.Upgrader
	AuctionLobby   service.AuctionLobby
	BidsService    service.BidsService
}
