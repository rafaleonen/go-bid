package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rafaleonen/go-bid/internal/api"
	"github.com/rafaleonen/go-bid/internal/service"
)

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

	api := api.Api{
		Router:      chi.NewMux(),
		UserService: service.NewUserService(pool),
	}

	api.BindRoutes()

	fmt.Println("Starting server on port :8080")

	if err := http.ListenAndServe(":8080", api.Router); err != nil {
		panic(err)
		os.Exit(1)
	}
}
