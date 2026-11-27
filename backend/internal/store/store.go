package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"strings"
	"surveyhub/migrations"
	"sync"
)

var Tables = []string{"users", "workspaces", "members", "surveys", "versions", "responses", "uploads", "sessions", "invitations", "resets", "activities", "exports"}

type Executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}
type Store struct {
	DB       *sql.DB
	exec     Executor
	Postgres bool
	mu       *sync.Mutex
}

func Open(dsn, dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	driver := "sqlite"
	if dsn == "" {
		dsn = filepath.Join(dir, "surveyhub.db") + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	} else if strings.HasPrefix(dsn, "postgres") {
		driver = "pgx"
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(10)
	}
	s := &Store{DB: db, exec: db, Postgres: driver == "pgx", mu: &sync.Mutex{}}
	err = migrations.Apply(db)
	if err != nil {
		db.Close()
		return nil, err
	}
	return s, err
}
func (s *Store) q(q string) string {
	if !s.Postgres {
		return q
	}
	n := 0
	return replace(q, &n)
}
func replace(q string, n *int) string {
	for strings.Contains(q, "?") {
		*n++
		q = strings.Replace(q, "?", fmt.Sprintf("$%d", *n), 1)
	}
	return q
}
func (s *Store) Put(table, id, scope, date string, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	_, e = s.exec.ExecContext(context.Background(), s.q("INSERT INTO "+table+" (id,scope,created_at,payload) VALUES (?,?,?,?) ON CONFLICT (id) DO UPDATE SET scope=excluded.scope, payload=excluded.payload"), id, scope, date, string(b))
	return e
}
func (s *Store) Get(table, id string, v any) error {
	var b string
	e := s.exec.QueryRowContext(context.Background(), s.q("SELECT payload FROM "+table+" WHERE id=?"), id).Scan(&b)
	if e != nil {
		return e
	}
	return json.Unmarshal([]byte(b), v)
}
func (s *Store) Delete(table, id string) error {
	_, e := s.exec.ExecContext(context.Background(), s.q("DELETE FROM "+table+" WHERE id=?"), id)
	return e
}
func List[T any](s *Store, table, scope string) ([]T, error) {
	q := "SELECT payload FROM " + table
	args := []any{}
	if scope != "*" {
		q += " WHERE scope=?"
		args = append(args, scope)
	}
	q += " ORDER BY created_at DESC"
	rows, e := s.exec.QueryContext(context.Background(), s.q(q), args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		var b string
		var v T
		if e = rows.Scan(&b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal([]byte(b), &v); e != nil {
			return nil, e
		}
		items = append(items, v)
	}
	return items, rows.Err()
}
func (s *Store) Transaction(fn func(*Store) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, e := s.DB.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	t := &Store{DB: s.DB, exec: tx, Postgres: s.Postgres, mu: s.mu}
	if s.Postgres {
		var id int
		if e = tx.QueryRow("SELECT id FROM transaction_lock WHERE id=1 FOR UPDATE").Scan(&id); e != nil {
			return e
		}
	}
	if e = fn(t); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) Backup(path string) error {
	if s.Postgres {
		return fmt.Errorf("gunakan pg_dump untuk PostgreSQL")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.DB.Exec("VACUUM INTO ?", path)
	return err
}
