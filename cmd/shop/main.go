package main

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/thanoslabs/shop/internal/catalog"
	"github.com/thanoslabs/shop/internal/web"
)

func main() {
	dataDir := env("DATA_DIR", "./data")
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		log.Fatal(err)
	}
	store, err := catalog.Open(filepath.Join(dataDir, "catalog.json"))
	if err != nil {
		log.Fatal(err)
	}
	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		random := make([]byte, 32)
		if _, err := rand.Read(random); err != nil {
			log.Fatal(err)
		}
		sessionSecret = base64.RawURLEncoding.EncodeToString(random)
		log.Print("SESSION_SECRET not set; sessions will reset when the process restarts")
	}
	handler := web.New(store, web.Config{
		StoreName:      env("STORE_NAME", "My Wishlist"),
		Tagline:        env("STORE_TAGLINE", "My little internet clubhouse"),
		Currency:       env("CURRENCY", "USD"),
		AdminPass:      os.Getenv("ADMIN_PASSWORD"),
		StorePass:      os.Getenv("STORE_PASSWORD"),
		SessionKey:     []byte(sessionSecret),
		DataDir:        dataDir,
		ModelViewerURL: env("MODEL_VIEWER_URL", "https://ajax.googleapis.com/ajax/libs/model-viewer/4.4.0/model-viewer.min.js"),
	})
	port := env("PORT", "8080")
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("shop listening on :%s", port)
	log.Fatal(server.ListenAndServe())
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
