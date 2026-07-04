// Package response is the only place allowed to write to a gin.Context in
// this codebase. Handlers call response.New(ctx, data, err); nothing else
// should touch ctx.JSON directly.
package response

import (
	"github.com/gin-gonic/gin"

	"template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/errors/codes"
)

type envelope struct {
	Code    string  `json:"code"`
	Message string  `json:"message"`
	Data    any     `json:"data,omitempty"`
	Error   *string `json:"error,omitempty"`
}

func New(ctx *gin.Context, data any, err error) {
	if appErr := errors.FromError(err); appErr != nil {
		msg := appErr.Error()
		ctx.JSON(appErr.Code.HttpStatus(), envelope{
			Code:    string(appErr.Code),
			Message: appErr.Message,
			Error:   &msg,
		})
		return
	}
	ctx.JSON(codes.SUCCESS.HttpStatus(), envelope{
		Code:    string(codes.SUCCESS),
		Message: "ok",
		Data:    data,
	})
}
