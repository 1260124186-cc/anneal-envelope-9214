package main

import (
	"log"
	"net/http"
	"os"

	"github.com/example/anneal-envelope/internal/audit"
	"github.com/example/anneal-envelope/internal/httpapi"
	"github.com/example/anneal-envelope/internal/recipe"
	"github.com/example/anneal-envelope/internal/service"
)

func main() {
	address := os.Getenv("ANNEAL_ENVELOPE_ADDR")
	if address == "" {
		address = ":8092"
	}
	handler := httpapi.New(service.New(recipe.NewCatalog(), audit.NewLedger()))
	log.Printf("anneal-envelope listening on %s", address)
	log.Fatal(http.ListenAndServe(address, handler.Routes()))
}
