package chain

import "fmt"

type OrderHandler struct {
	BaseHandler
}

func (h *OrderHandler) Handle(ctx *Context) error {
	user, _ := ctx.GetValue("user")
	ctx.Response.StatusCode = 200
	ctx.Response.Message = fmt.Sprintf("create order success, user=%s", user)
	fmt.Printf("[Order] business done user=%q action=%s\n", user, ctx.Request.Action)
	return h.CallNext(ctx)
}
