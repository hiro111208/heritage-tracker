package main

import (
	"crypto/rsa"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hiro111208/heritage-tracker/internal/middleware"
)

func main() {
	privateKeyPath := flag.String("private-key", "", "path to RSA private key PEM")
	subject := flag.String("sub", "", "user UUID")
	issuer := flag.String("iss", "https://example.supabase.co/auth/v1", "token issuer")
	flag.Parse()

	if *privateKeyPath == "" || *subject == "" {
		fmt.Fprintln(os.Stderr, "private-key and sub are required")
		os.Exit(1)
	}

	pemBytes, err := os.ReadFile(*privateKeyPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unable to read private key")
		os.Exit(1)
	}
	key, err := middleware.ParseRSAPrivateKeyPEM(string(pemBytes))
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid private key")
		os.Exit(1)
	}

	token, err := sign(*key, *subject, *issuer)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unable to sign token")
		os.Exit(1)
	}
	fmt.Print(token)
}

func sign(key rsa.PrivateKey, subject, issuer string) (string, error) {
	claims := jwt.MapClaims{
		"sub": subject,
		"iss": issuer,
		"aud": "authenticated",
		"exp": time.Now().Add(12 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(&key)
}
