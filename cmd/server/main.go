// Command server runs the Friendly Neighborhood website.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/eric-s-s/friendly-neighborhood/internal/auth"
	"github.com/eric-s-s/friendly-neighborhood/internal/server"
)

func main() {
	addr := ":" + envOr("PORT", "8080")

	users := auth.NewMemoryUserStore()
	// There is no sign-up yet; DEMO_USER / DEMO_PASSWORD seed one account for trying it out.
	if u, p := os.Getenv("DEMO_USER"), os.Getenv("DEMO_PASSWORD"); u != "" && p != "" {
		if err := users.Add(u, p); err != nil {
			log.Fatal(err)
		}
	}

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, server.New(users, auth.NewMemorySessionStore())))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
