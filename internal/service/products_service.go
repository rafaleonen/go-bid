package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafaleonen/go-bid/internal/store/pgstore"
)

type ProductService struct {
	pool    *pgxpool.Pool
	queries *pgstore.Queries
}

func NewProductService(pool *pgxpool.Pool) ProductService {
	return ProductService{
		pool:    pool,
		queries: pgstore.New(pool),
	}
}

func (ps *ProductService) CreateProduct(ctx context.Context, sellerId uuid.UUID, productName, description string, basePrice int32, auctionEnd time.Time) (uuid.UUID, error) {
	id, err := ps.queries.CreateProduct(ctx, pgstore.CreateProductParams{
		SellerID:    sellerId,
		ProductName: productName,
		Description: description,
		BasePrice:   int32(basePrice),
		AuctionEnd:  auctionEnd,
	})

	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (ps *ProductService) ListProducts(ctx context.Context, page, pageSize int32) ([]pgstore.ListProductsRow, int64, error) {
	products, err := ps.queries.ListProducts(ctx, pgstore.ListProductsParams{
		PageSize:   pageSize,
		PageOffset: (page - 1) * pageSize,
	})

	if err != nil {
		return nil, 0, err
	}

	total, err := ps.queries.CountProducts(ctx)

	if err != nil {
		return nil, 0, err
	}

	// sqlc returns nil when there are no rows; an empty slice encodes as [] instead of null
	if products == nil {
		products = []pgstore.ListProductsRow{}
	}

	return products, total, nil
}

var ErrProductNotFound = errors.New("product not found.")

func (ps *ProductService) GetProductById(ctx context.Context, product_id uuid.UUID) (pgstore.Product, error) {
	product, err := ps.queries.GetProductById(ctx, product_id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgstore.Product{}, ErrProductNotFound
		}

		return pgstore.Product{}, err
	}

	return product, nil
}
