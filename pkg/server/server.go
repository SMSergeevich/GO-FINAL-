package server

import (
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
)

func Run() error {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	store, err := db.New(dbFile)
	if err != nil {
		return err
	}
	defer store.Close()

	mux := http.NewServeMux()
	api.Register(mux, store)
	mux.Handle("/", http.FileServer(http.Dir("web")))

	log.Printf("starting server on :%s (db=%s)", port, dbFile)
	return http.ListenAndServe(":"+port, mux)
}
