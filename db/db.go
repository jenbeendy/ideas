package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/ideas/model"
	_ "github.com/mattn/go-sqlite3"
)

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS ideas (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    date       TEXT NOT NULL UNIQUE,
    content    TEXT NOT NULL CHECK(length(content) > 0),
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_ideas_date ON ideas(date DESC);
`)
	return err
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) UpsertIdea(date, content string) (*model.Idea, error) {
	if content == "" {
		return nil, fmt.Errorf("content must not be empty")
	}
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO ideas (date, content) VALUES (?, ?)`,
		date, content,
	)
	if err != nil {
		return nil, err
	}
	return s.GetIdea(date)
}

func (s *Store) GetIdea(date string) (*model.Idea, error) {
	row := s.db.QueryRow(
		`SELECT id, date, content, created_at FROM ideas WHERE date = ?`, date,
	)
	var idea model.Idea
	err := row.Scan(&idea.ID, &idea.Date, &idea.Content, &idea.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &idea, nil
}

func (s *Store) ListIdeas(offset, limit int) ([]model.Idea, error) {
	rows, err := s.db.Query(
		`SELECT id, date, content, created_at FROM ideas ORDER BY date DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ideas []model.Idea
	for rows.Next() {
		var idea model.Idea
		if err := rows.Scan(&idea.ID, &idea.Date, &idea.Content, &idea.CreatedAt); err != nil {
			return nil, err
		}
		ideas = append(ideas, idea)
	}
	return ideas, rows.Err()
}

func (s *Store) CountIdeas() (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM ideas`).Scan(&count)
	return count, err
}
