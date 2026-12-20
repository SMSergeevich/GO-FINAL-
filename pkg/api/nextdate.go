package api

import (
	"net/http"
	"time"

	"go_final_project/pkg/nextdate"
)

func (a *API) nextDate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	now, err := time.Parse("20060102", q.Get("now"))
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		return
	}
	next, err := nextdate.NextDate(now, q.Get("date"), q.Get("repeat"))
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}
