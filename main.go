package main

import (
	"log"
	"net/http"
	"os"

	"shortener/internal/app"
	"shortener/internal/storage"
)

func main() {
	addr := getEnv("ADDR", ":8080")
	baseURL := getEnv("BASE_URL", "http://localhost:8080")

	a := app.New(storage.NewMemory(), baseURL)

	log.Printf("shortener listening on %s (base url %s)", addr, baseURL)
	if err := http.ListenAndServe(addr, a.Router()); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
