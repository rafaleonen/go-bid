package user

import (
	"context"

	"github.com/rafaleonen/go-bid/internal/validator"
)

type LoginUserReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (req LoginUserReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.Maches(req.Email, validator.EmailRX), "email", "this field must be a valid email")
	eval.CheckField(validator.NotBlank(req.Password), "password", "this field must cannot be empty")

	return eval
}
