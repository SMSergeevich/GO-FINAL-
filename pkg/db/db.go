package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("task not found")

type Task struct {
	ID      int64  `db:"id"      json:"id,string"`
	Date    string `db:"date"    json:"date"`
	Title   string `db:"title"   json:"title"`
	Comment string `db:"comment" json:"comment"`
	Repeat  string `db:"repeat"  json:"repeat"`
}

type Storage struct{ db *sqlx.DB }

func New(path string) (*Storage, error) {
	conn, err := sqlx.Connect("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS scheduler (
			id      INTEGER PRIMARY KEY AUTOINCREMENT,
			date    CHAR(8) NOT NULL,
			title   VARCHAR(255) NOT NULL,
			comment TEXT NOT NULL DEFAULT '',
			repeat  VARCHAR(255) NOT NULL DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
	`); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Storage{db: conn}, nil
}

func (s *Storage) Close() error { return s.db.Close() }

func (s *Storage) Create(t *Task) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`,
		t.Date, t.Title, t.Comment, t.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Storage) Get(id int64) (*Task, error) {
	var t Task
	err := s.db.Get(&t, `SELECT * FROM scheduler WHERE id=?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &t, err
}

func (s *Storage) Update(t *Task) error {
	res, err := s.db.Exec(
		`UPDATE scheduler SET date=?, title=?, comment=?, repeat=? WHERE id=?`,
		t.Date, t.Title, t.Comment, t.Repeat, t.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Storage) Delete(id int64) error {
	res, err := s.db.Exec(`DELETE FROM scheduler WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Storage) List(search string, limit int) ([]Task, error) {
	var (
		rows []Task
		err  error
	)
	if search == "" {
		err = s.db.Select(&rows,
			`SELECT * FROM scheduler ORDER BY date ASC LIMIT ?`, limit)
	} else {
		like := "%" + search + "%"
		err = s.db.Select(&rows, `
			SELECT * FROM scheduler
			WHERE title LIKE ?
			   OR comment LIKE ?
			   OR (substr(date,7,2)||'.'||substr(date,5,2)||'.'||substr(date,1,4)) LIKE ?
			ORDER BY date ASC LIMIT ?`,
			like, like, like, limit)
	}
	return rows, err
}
