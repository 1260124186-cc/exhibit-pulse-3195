package main

import (
	"example.com/exhibit-pulse/internal/api"
	"example.com/exhibit-pulse/internal/clock"
	"example.com/exhibit-pulse/internal/id"
	"example.com/exhibit-pulse/internal/service"
	"example.com/exhibit-pulse/internal/store"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	repository := store.NewMemory()
	now := time.Now().UTC()
	if err := store.LoadDemo(repository, now); err != nil {
		log.Fatalf("load demo: %v", err)
	}
	application := service.New(repository, id.NewGenerator(), clock.System{})
	address := os.Getenv("EXHIBIT_PULSE_ADDR")
	if address == "" {
		address = ":8080"
	}
	server := &http.Server{Addr: address, Handler: api.New(application), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("exhibit-pulse listening on %s", address)
	log.Fatal(server.ListenAndServe())
}
