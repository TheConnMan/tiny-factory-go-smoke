package main

import (
	"log"
	"net/http"
	"os"

	"github.com/TheConnMan/tiny-factory-go-smoke/internal/bookmark"
	"github.com/TheConnMan/tiny-factory-go-smoke/internal/httpapi"
	"github.com/TheConnMan/tiny-factory-go-smoke/internal/store/memory"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	store := memory.NewStore()
	svc := bookmark.NewService(store)
	srv := httpapi.NewServer(svc)

	addr := ":" + port
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, srv.Router()); err != nil {
		log.Fatal(err)
	}
}
