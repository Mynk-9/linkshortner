package main

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/linkshortner/internal/config"
)

func main() {
	if err := config.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}
	c := config.Get()
	if c == nil || c.Auth.Token == "" {
		fmt.Fprintln(os.Stderr, "Set AUTH_TOKEN to the JWT signing secret (e.g. export AUTH_TOKEN=your-secret), then use the output as: Authorization: Bearer <jwt>")
		os.Exit(1)
	}
	claims := jwt.MapClaims{
		"sub": "mayank",
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(c.Auth.Token))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(signed)
}
