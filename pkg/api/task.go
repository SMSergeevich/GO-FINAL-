package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go_final_project/pkg/db"
	"go_final_project/pkg/nextdate"
)

type taskInput struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func (a *API) task(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.getTask(w, r)
	case http.MethodPost:
		a.createTask(w, r)
	case http.MethodPut:
		a.updateTask(w, r)
	case http.MethodDelete:
		a.deleteTask(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *API) createTask(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var in taskInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, "invalid json")
		return
	}
	if in.Title == "" {
		writeError(w, "title is required")
		return
	}

	date, err := prepareDate(time.Now(), in.Date, in.Repeat)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	t := db.Task{
		Date:    date,
		Title:   in.Title,
		Comment: in.Comment,
		Repeat:  in.Repeat,
	}
	id, err := a.store.Create(&t)
	if err != nil {
		writeError(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": fmt.Sprintf("%d", id)})
}
func (a *API) updateTask(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var in taskInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, "invalid json")
		return
	}

	// id обязателен и должен существовать
	id, err := strconv.ParseInt(in.ID, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, "invalid id")
		return
	}
	if _, err := a.store.Get(id); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, "task not found")
			return
		}
		writeError(w, err.Error())
		return
	}

	// title обязателен
	if in.Title == "" {
		writeError(w, "title is required")
		return
	}

	// дата и repeat — через prepareDate
	date, err := prepareDate(time.Now(), in.Date, in.Repeat)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	t := db.Task{
		ID:      id,
		Date:    date,
		Title:   in.Title,
		Comment: in.Comment,
		Repeat:  in.Repeat,
	}
	if err := a.store.Update(&t); err != nil {
		writeError(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

// prepareDate применяет правила даты из ТЗ:
//   - "" или "today" → сегодняшняя дата;
//   - иначе — проверка формата YYYYMMDD;
//   - если repeat задан — он должен быть валидным;
//   - дата в прошлом: с repeat — сдвигаем по правилу, без repeat — на сегодня.
func prepareDate(now time.Time, date, repeat string) (string, error) {
	today := now.Format("20060102")
	if date == "" || date == "today" {
		date = today
	}
	if _, err := time.Parse("20060102", date); err != nil {
		return "", errors.New("invalid date format")
	}
	if repeat != "" {
		if _, err := nextdate.NextDate(now, date, repeat); err != nil {
			return "", fmt.Errorf("invalid repeat rule: %w", err)
		}
	}
	if date < today { // для YYYYMMDD лексикографическое сравнение == численному
		if repeat != "" {
			return nextdate.NextDate(now, date, repeat)
		}
		return today, nil
	}
	return date, nil
}
func (a *API) getTask(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, t)
}

func (a *API) deleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, "invalid id")
		return
	}
	if err := a.store.Delete(id); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, "task not found")
			return
		}
		writeError(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}
