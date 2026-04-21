package main

import (
	"log"

	"video-streaming-go/internal/app"
	"video-streaming-go/internal/config"
)

func main() {
	cfg := config.Load()

	runtime, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("listening on %s", cfg.Addr)
	log.Fatal(runtime.Server.ListenAndServe())
}
