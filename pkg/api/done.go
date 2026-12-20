package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"go_final_project/pkg/db"
	"go_final_project/pkg/nextdate"
)

func (a *API) taskDone(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, "invalid id")
		return
	}

	t, err := a.store.Get(id)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, "task not found")
			return
		}
		writeError(w, err.Error())
		return
	}

	// Без repeat — просто удаляем задачу.
	if t.Repeat == "" {
		if err := a.store.Delete(id); err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}

	// С repeat — переносим на следующую дату.
	next, err := nextdate.NextDate(time.Now(), t.Date, t.Repeat)
	if err != nil {
		writeError(w, err.Error())
		return
	}
	t.Date = next
	if err := a.store.Update(t); err != nil {
		writeError(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}
