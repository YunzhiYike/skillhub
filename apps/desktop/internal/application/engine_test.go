package application

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/demo"
)

type memoryCredentials struct{ token string }

func (m *memoryCredentials) Get(string) (string, error)   { return m.token, nil }
func (m *memoryCredentials) Set(_ string, t string) error { m.token = t; return nil }
func (m *memoryCredentials) Delete(string) error          { m.token = ""; return nil }

func waitTask(t *testing.T, e *Engine, id string) contract.Task {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		var task contract.Task
		if err := e.Store.Get(context.Background(), "tasks", id, &task); err != nil {
			t.Fatal(err)
		}
		if task.Status != "queued" && task.Status != "running" {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("task did not finish")
	return contract.Task{}
}
func TestProjectApplicationUpdateUninstallAndPersistence(t *testing.T) {
	dir := t.TempDir()
	vault := &memoryCredentials{}
	e, err := Open(context.Background(), dir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	example := demo.Skills()[0]
	example.Name = "👩🏽‍💻中文代码评审🚀"
	s, err := e.SaveSkill(example)
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.SaveProject(contract.Project{Name: "isolated-project", Path: t.TempDir(), Channels: []string{"codex", "cursor"}})
	if err != nil {
		t.Fatal(err)
	}
	request := contract.ApplyRequest{SkillIDs: []string{s.ID}, ProjectIDs: []string{p.ID}, ChannelIDs: []string{"codex", "cursor"}, Scope: "project"}
	task, err := e.QueueApply(request)
	if err != nil {
		t.Fatal(err)
	}
	done := waitTask(t, e, task.ID)
	if done.Status != "completed" {
		t.Fatalf("install failed: %+v", done)
	}
	for _, rel := range []string{".agents/skills", ".cursor/skills"} {
		if _, err = os.Stat(filepath.Join(p.Path, rel, s.Name, "SKILL.md")); err != nil {
			t.Fatal(err)
		}
	}
	s.Version = "1.4.3"
	s.Files[0].Content += "\nNew revision"
	s, err = e.SaveSkill(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.QueueApply(request); err == nil {
		t.Fatal("overwrite was not confirmed")
	}
	request.Overwrite = true
	task, err = e.QueueApply(request)
	if err != nil {
		t.Fatal(err)
	}
	if done = waitTask(t, e, task.ID); done.Status != "completed" {
		t.Fatalf("update failed: %+v", done)
	}
	snapshot, err := e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Installations) != 2 {
		t.Fatalf("duplicate installation records: %d", len(snapshot.Installations))
	}
	for _, in := range snapshot.Installations {
		if err = e.Uninstall(in.ID); err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stat(in.Path); !os.IsNotExist(err) {
			t.Fatal("uninstall restored an intermediate managed version")
		}
	}
	if err = e.Close(); err != nil {
		t.Fatal(err)
	}
	e, err = Open(context.Background(), dir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	snapshot, err = e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Skills) != 1 || snapshot.Skills[0].Version != "1.4.3" || len(snapshot.Installations) != 0 {
		t.Fatal("workspace did not persist across restart")
	}
}
func TestSyncDetectsConflictsAndKeepsBoth(t *testing.T) {
	var mu sync.Mutex
	records := map[string]contract.SyncRecord{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer isolated-token" {
			w.WriteHeader(401)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": "unauthorized"}})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/api/v1/sync":
			if r.Method == "GET" {
				rows := []contract.SyncRecord{}
				for _, v := range records {
					rows = append(rows, v)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": rows})
				return
			}
			var in contract.SyncPush
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				w.WriteHeader(400)
				return
			}
			old := records[in.Skill.ID]
			if old.Revision != in.ExpectedRevision {
				w.WriteHeader(409)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": "conflict"}})
				return
			}
			in.Skill.Hash = bundle.Hash(in.Skill)
			next := contract.SyncRecord{Skill: in.Skill, Revision: old.Revision + 1}
			records[in.Skill.ID] = next
			_ = json.NewEncoder(w).Encode(map[string]any{"data": next})
		case "/api/v1/notifications", "/api/v1/publications":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	e.Cloud.Configure(server.URL, "isolated-token")
	e.mu.Lock()
	e.user = &contract.User{ID: "isolated-user"}
	e.mu.Unlock()
	s, err := e.SaveSkill(demo.Skills()[0])
	if err != nil {
		t.Fatal(err)
	}
	task, err := e.QueueSync()
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, task.ID); done.Status != "completed" {
		t.Fatalf("initial sync failed: %+v", done)
	}
	mu.Lock()
	r := records[s.ID]
	r.Skill.Files = append([]contract.File(nil), r.Skill.Files...)
	r.Skill.Files[0].Content += "\nRemote edit"
	r.Skill.Version = "1.5.0"
	r.Skill.Hash = bundle.Hash(r.Skill)
	r.Revision++
	records[s.ID] = r
	mu.Unlock()
	s.Files = append([]contract.File(nil), s.Files...)
	s.Files[0].Content += "\nLocal edit"
	if s, err = e.SaveSkill(s); err != nil {
		t.Fatal(err)
	}
	task, err = e.QueueSync()
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, task.ID); done.Status != "failed" && done.Status != "partial" {
		t.Fatal("concurrent edits were silently overwritten")
	}
	conflicts, err := e.Conflicts()
	if err != nil || len(conflicts) != 1 {
		t.Fatalf("conflict missing: %v", err)
	}
	if err = e.ResolveConflict(s.ID, "both"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		snapshot, er := e.Snapshot()
		if er != nil {
			t.Fatal(er)
		}
		if len(snapshot.Skills) == 2 && snapshot.Skills[0].SyncStatus == "synced" && snapshot.Skills[1].SyncStatus == "synced" {
			for _, s := range snapshot.Skills {
				if _, er = os.Stat(filepath.Join(e.DataDir, "library", s.ID, s.Hash, "SKILL.md")); er != nil {
					t.Fatal("synced content not materialized", er)
				}
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("keep-both resolution failed")
}
