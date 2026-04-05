package main

import (
	"fmt"

	"design-pattern/internal/chain"
)

func main() {
	entry := buildOrderChain(2)

	requests := []chain.Request{
		{Path: "/api/order", User: "alice", Action: "create_order"},
		{Path: "/api/order", User: "", Action: "create_order"},
		{Path: "/api/order", User: "bob", Action: "create_order"},
		{Path: "/api/order", User: "bob", Action: "create_order"},
		{Path: "/api/order", User: "bob", Action: "create_order"},
	}

	for i, req := range requests {
		fmt.Printf("\n=== Request %d ===\n", i+1)

		ctx := chain.NewContext(req)
		err := entry.Handle(ctx)
		if err != nil {
			fmt.Printf("Result: FAILED status=%d message=%q err=%v\n",
				ctx.Response.StatusCode, ctx.Response.Message, err)
			continue
		}

		fmt.Printf("Result: OK status=%d message=%q\n",
			ctx.Response.StatusCode, ctx.Response.Message)
	}
}

func buildOrderChain(limit int) chain.Handler {
	logging := &chain.LoggingHandler{}
	auth := &chain.AuthHandler{}
	rateLimit := chain.NewRateLimitHandler(limit)
	order := &chain.OrderHandler{}

	logging.SetNext(auth).SetNext(rateLimit).SetNext(order)
	return logging
}
