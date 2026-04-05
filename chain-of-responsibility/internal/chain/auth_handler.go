package chain

import (
	"errors"
	"fmt"
)

type AuthHandler struct {
	BaseHandler
}

func (h *AuthHandler) Handle(ctx *Context) error {
	if ctx.Request.User == "" {
		ctx.Response.StatusCode = 401
		ctx.Response.Message = "unauthorized: missing user"
		return errors.New("auth failed")
	}

	ctx.SetValue("user", ctx.Request.User)
	fmt.Printf("[Auth] pass user=%q\n", ctx.Request.User)
	return h.CallNext(ctx)
}
