package user

import (
	"context"

	"github.com/rafaleonen/go-bid/internal/validator"
)

type CreateUserReq struct {
	UserName string `json:"user_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Bio      string `json:"bio"`
}

func (req CreateUserReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	// empty checks
	eval.CheckField(validator.NotBlank(req.UserName), "user_name", "this field cannot be empty.")
	eval.CheckField(validator.NotBlank(req.Email), "email", "this field cannot be empty.")
	eval.CheckField(validator.NotBlank(req.Bio), "bio", "this field cannot be empty.")

	// size checks
	eval.CheckField(validator.MinChars(req.Bio, 10) && validator.MaxChars(req.Bio, 255), "bio", "this field must have a length between 10 and 255.")
	eval.CheckField(validator.MinChars(req.Password, 6), "password", "this field must be bigger than 6 chars.")

	// regex
	eval.CheckField(validator.Maches(req.Email, validator.EmailRX), "email", "this field must be an email.")

	return eval
}
