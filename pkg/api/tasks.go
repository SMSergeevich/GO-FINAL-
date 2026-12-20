package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

const tasksLimit = 50

func (a *API) tasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	list, err := a.store.List(search, tasksLimit)
	if err != nil {
		writeError(w, err.Error())
		return
	}
	if list == nil {
		list = []db.Task{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": list})
}
