package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"

	"github.com/ideas/db"
	"github.com/ideas/handler"
)

//go:embed static
var staticFS embed.FS

func main() {
	dbPath := flag.String("db", "ideas.sqlite", "sqlite db path")
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	store, err := db.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	h := handler.NewHandler(store)
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/ideas/{date}", h.UpsertIdea)
	mux.HandleFunc("GET /api/ideas/{date}", h.GetIdea)
	mux.HandleFunc("GET /api/ideas", h.ListIdeas)

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("static fs: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))

	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
