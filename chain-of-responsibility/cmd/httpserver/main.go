package main

import (
	"log"
	"net/http"

	"design-pattern/internal/httpchain"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/public", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpchain.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "method not allowed",
			})
			return
		}

		httpchain.WriteJSON(w, http.StatusOK, map[string]string{
			"message": "public ok",
		})
	})

	limiter := httpchain.NewUserRateLimiter(2)
	order := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpchain.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "method not allowed",
			})
			return
		}

		user, _ := httpchain.UserFromContext(r.Context())
		httpchain.WriteJSON(w, http.StatusOK, map[string]string{
			"message": "create order success",
			"user":    user,
		})
	})

	// 显式责任链：Logging -> Auth -> RateLimit -> order
	orderChain := httpchain.Chain(
		order,
		httpchain.Logging(),
		httpchain.Auth(),
		httpchain.RateLimit(limiter),
	)
	mux.Handle("/api/order", orderChain)

	addr := ":8081"
	log.Printf("http server started at %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
