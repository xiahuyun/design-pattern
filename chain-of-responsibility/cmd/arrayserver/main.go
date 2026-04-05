package main

import (
	"fmt"

	"design-pattern/internal/arraychain"
)

func main() {
	chain := arraychain.NewChain(
		&arraychain.LoggingHandler{},
		&arraychain.AuthHandler{},
		arraychain.NewRateLimitHandler(2),
		&arraychain.OrderHandler{},
	)

	requests := []arraychain.Request{
		{Path: "/api/order", User: "alice", Action: "create_order"},
		{Path: "/api/order", User: "", Action: "create_order"},
		{Path: "/api/order", User: "bob", Action: "create_order"},
		{Path: "/api/order", User: "bob", Action: "create_order"},
		{Path: "/api/order", User: "bob", Action: "create_order"},
	}

	for i, req := range requests {
		fmt.Printf("\n=== Array Request %d ===\n", i+1)

		ctx := arraychain.NewContext(req)
		err := chain.Handle(ctx)
		if err != nil {
			fmt.Printf("Result: FAILED status=%d message=%q err=%v\n",
				ctx.Response.StatusCode, ctx.Response.Message, err)
			continue
		}

		fmt.Printf("Result: OK status=%d message=%q\n",
			ctx.Response.StatusCode, ctx.Response.Message)
	}
}
