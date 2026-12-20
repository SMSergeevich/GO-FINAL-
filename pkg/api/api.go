package api

import (
	"encoding/json"
	"net/http"

	"go_final_project/pkg/db"
)

type API struct {
	store *db.Storage
}

func Register(mux *http.ServeMux, store *db.Storage) {
	a := &API{store: store}
	mux.HandleFunc("/api/signin", a.signin)
	mux.HandleFunc("/api/nextdate", a.nextDate)
	mux.HandleFunc("/api/tasks", auth(a.tasks))
	mux.HandleFunc("/api/task/done", auth(a.taskDone))
	mux.HandleFunc("/api/task", auth(a.task))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}
