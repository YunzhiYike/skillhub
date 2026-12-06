package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/gogf/gf/v2/database/gdb"
	"skillhub/apps/desktop/migrations"
	"skillhub/contract"
	"skillhub/internal/identity"
	"skillhub/internal/sqlite"
)

var ErrNotFound = errors.New("内容不存在")

type Store struct{ DB gdb.DB }

func Open(ctx context.Context, path string) (*Store, error) {
	db, e := sqlite.Open(ctx, path, migrations.Files)
	return &Store{DB: db}, e
}
func (s *Store) Put(ctx context.Context, kind, id string, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	_, e = s.DB.Exec(ctx, "INSERT INTO records(kind,id,data,updated_at) VALUES(?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET data=excluded.data,updated_at=excluded.updated_at", kind, id, string(b), identity.Now())
	return e
}

// EnsureChannel adds new built-in channels without replacing user configuration.
func (s *Store) EnsureChannel(ctx context.Context, channel contract.Channel) error {
	data, err := json.Marshal(channel)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, "INSERT INTO records(kind,id,data,updated_at) VALUES('channels',?,?,?) ON CONFLICT(kind,id) DO UPDATE SET data=json_set(records.data,'$.autoLoadMode',?,'$.startupFile',?) WHERE coalesce(json_extract(records.data,'$.autoLoadMode'),'')=''", channel.ID, string(data), identity.Now(), channel.AutoLoadMode, channel.StartupFile)
	return err
}
func (s *Store) Get(ctx context.Context, kind, id string, out any) error {
	r, e := s.DB.GetOne(ctx, "SELECT data FROM records WHERE kind=? AND id=?", kind, id)
	if e != nil {
		return e
	}
	if r.IsEmpty() {
		return ErrNotFound
	}
	return json.Unmarshal([]byte(r["data"].String()), out)
}
func (s *Store) Delete(ctx context.Context, kind, id string) error {
	_, e := s.DB.Exec(ctx, "DELETE FROM records WHERE kind=? AND id=?", kind, id)
	return e
}
func (s *Store) List(ctx context.Context, kind string, out any) error {
	r, e := s.DB.GetAll(ctx, "SELECT data FROM records WHERE kind=? ORDER BY updated_at DESC", kind)
	if e != nil {
		return e
	}
	raw := make([]json.RawMessage, 0, len(r))
	for _, row := range r {
		raw = append(raw, json.RawMessage(row["data"].String()))
	}
	b, e := json.Marshal(raw)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, out)
}
func (s *Store) Close(ctx context.Context) error { return s.DB.Close(ctx) }

func (s *Store) ReplaceInstallation(ctx context.Context, previousID string, in contract.Installation) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return s.DB.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec("INSERT INTO records(kind,id,data,updated_at) VALUES('installations',?,?,?)", in.ID, string(b), identity.Now()); err != nil {
			return err
		}
		if previousID != "" {
			_, err := tx.Exec("DELETE FROM records WHERE kind='installations' AND id=?", previousID)
			return err
		}
		return nil
	})
}

func (s *Store) ClaimTask(ctx context.Context, id string) (bool, error) {
	r, err := s.DB.Exec(ctx, "UPDATE records SET data=json_set(data,'$.status','running'),updated_at=? WHERE kind='tasks' AND id=? AND json_extract(data,'$.status')='queued'", identity.Now(), id)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}
