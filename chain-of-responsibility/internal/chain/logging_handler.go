package chain

import (
	"fmt"
	"time"
)

type LoggingHandler struct {
	BaseHandler
}

func (h *LoggingHandler) Handle(ctx *Context) error {
	start := time.Now()
	fmt.Printf("[Logging] start path=%s action=%s user=%q\n",
		ctx.Request.Path, ctx.Request.Action, ctx.Request.User)

	err := h.CallNext(ctx)

	fmt.Printf("[Logging] end status=%d cost=%s\n",
		ctx.Response.StatusCode, time.Since(start))
	return err
}
