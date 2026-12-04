package main

import (
	"context"
	"encoding/gob"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rafaleonen/go-bid/internal/api"
	"github.com/rafaleonen/go-bid/internal/service"
)

func init() {
	gob.Register(uuid.UUID{})
}

func main() {
	if err := godotenv.Load(); err != nil {
		panic(err)
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, fmt.Sprintf("user=%s password=%s host=%s port=%s dbname=%s",
		os.Getenv("GOBID_POSTGRES_USER"),
		os.Getenv("GOBID_POSTGRES_PASSWORD"),
		os.Getenv("GOBID_POSTGRES_HOST"),
		os.Getenv("GOBID_POSTGRES_PORT"),
		os.Getenv("GOBID_POSTGRES_DB"),
	))

	if err != nil {
		panic(err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		panic(err)
	}

	s := scs.New()
	s.Store = pgxstore.New(pool)
	s.Lifetime = 24 * time.Hour
	s.Cookie.HttpOnly = true
	s.Cookie.SameSite = http.SameSiteLaxMode

	api := api.Api{
		Router:         chi.NewMux(),
		UserService:    service.NewUserService(pool),
		ProductService: service.NewProductService(pool),
		Sessions:       s,
		WsUpgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		AuctionLobby: service.AuctionLobby{
			Rooms: make(map[uuid.UUID]*service.AuctionRoom),
		},
		BidsService: service.NewBidsService(pool),
	}

	api.BindRoutes()

	fmt.Println("Starting server on port :8080")

	if err := http.ListenAndServe(":8080", api.Router); err != nil {
		panic(err)
	}
}
