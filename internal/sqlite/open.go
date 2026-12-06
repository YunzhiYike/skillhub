package sqlite

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

// Open applies ordered, embedded migrations on a single-writer SQLite pool.
func Open(ctx context.Context, filename string, migrations fs.FS) (gdb.DB, error) {
	if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
		return nil, err
	}
	db, err := gdb.New(gdb.ConfigNode{Type: "sqlite", Name: filename, Extra: "busy_timeout=5000&foreign_keys=ON&journal_mode=WAL"})
	if err != nil {
		return nil, err
	}
	pool, err := db.Master()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(1)
	pool.SetMaxIdleConns(1)
	if err = pool.PingContext(ctx); err != nil {
		return nil, err
	}
	if _, err = db.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)"); err != nil {
		return nil, err
	}
	paths, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	for _, name := range paths {
		row, e := db.GetOne(ctx, "SELECT version FROM schema_migrations WHERE version=?", name)
		if e != nil {
			return nil, e
		}
		if !row.IsEmpty() {
			continue
		}
		body, e := fs.ReadFile(migrations, name)
		if e != nil {
			return nil, e
		}
		e = db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			for _, stmt := range strings.Split(string(body), ";") {
				if strings.TrimSpace(stmt) == "" {
					continue
				}
				if _, e := tx.Exec(stmt); e != nil {
					return fmt.Errorf("migration %s: %w", name, e)
				}
			}
			_, e := tx.Exec("INSERT INTO schema_migrations(version) VALUES (?)", name)
			return e
		})
		if e != nil {
			_ = db.Close(ctx)
			return nil, e
		}
	}
	_ = os.Chmod(filename, 0600)
	return db, nil
}
