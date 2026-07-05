// main.go: process entrypoint — loads config, builds the app, serves HTTP with sane timeouts.
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/app"
	"github.com/ncongduy/go-mvc-template/internal/config"
)

func main() {
	cfg := config.Load()
	handler, err := app.New(cfg)
	if err != nil {
		log.Fatalf("startup: %v", err)
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Printf("listening on http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
