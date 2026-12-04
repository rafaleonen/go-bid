package product

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rafaleonen/go-bid/internal/validator"
)

type CreateProductReq struct {
	SellerID    uuid.UUID `json:"seller_id"`
	ProductName string    `json:"product_name"`
	Description string    `json:"description"`
	BasePrice   int32     `json:"base_price"`
	AuctionEnd  time.Time `json:"auction_end"`
}

const minAuctionDuration = 2 * time.Hour

func (req CreateProductReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	// blank check
	eval.CheckField(validator.NotBlank(req.ProductName), "product_name", "this field cannot be blank.")
	eval.CheckField(validator.NotBlank(req.Description), "description", "this field cannot be blank.")

	// size check
	eval.CheckField(validator.MinChars(req.Description, 10) && validator.MaxChars(req.Description, 255), "description", "this field must have a length between 10 and 255.")

	// value check
	eval.CheckField(req.BasePrice > 0, "base_price", "this field must be greater than 0.")

	// time check
	eval.CheckField(req.AuctionEnd.Sub(time.Now()) > minAuctionDuration, "auction_end", "this field must be at least 2 hours of duration.")

	return eval
}
