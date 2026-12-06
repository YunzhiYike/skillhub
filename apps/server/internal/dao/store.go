package dao

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"skillhub/apps/server/migrations"
	"skillhub/internal/sqlite"
)

// Store owns cloud persistence. It is handwritten, not generated DAO code.
type Store struct{ DB gdb.DB }

func Open(ctx context.Context, path string) (*Store, error) {
	db, e := sqlite.Open(ctx, path, migrations.Files)
	return &Store{DB: db}, e
}
func (s *Store) Close(ctx context.Context) error { return s.DB.Close(ctx) }
func (s *Store) One(ctx context.Context, q string, args ...any) (gdb.Record, error) {
	return s.DB.GetOne(ctx, q, args...)
}
func (s *Store) All(ctx context.Context, q string, args ...any) (gdb.Result, error) {
	return s.DB.GetAll(ctx, q, args...)
}
func (s *Store) Exec(ctx context.Context, q string, args ...any) error {
	_, e := s.DB.Exec(ctx, q, args...)
	return e
}
