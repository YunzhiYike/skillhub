package application

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"skillhub/contract"
	"skillhub/internal/demo"
)

func TestSyncNotificationsKeepOneSuccessAndEveryFailure(t *testing.T) {
	var fail atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/sync" && fail.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": "sync unavailable"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer server.Close()
	dir := t.TempDir()
	var e *Engine
	open := func() {
		t.Helper()
		var err error
		e, err = Open(context.Background(), dir, false, nil, &memoryCredentials{})
		if err != nil {
			t.Fatal(err)
		}
		e.Cloud.Configure(server.URL, "isolated-token")
	}
	open()
	t.Cleanup(func() { _ = e.Close() })
	run := func(status string) contract.Task {
		t.Helper()
		task, err := e.QueueSync()
		if err != nil {
			t.Fatal(err)
		}
		done := waitTask(t, e, task.ID)
		if done.Status != status {
			t.Fatalf("expected %s, got %+v", status, done)
		}
		return done
	}
	notices := func() []contract.Notification {
		t.Helper()
		var ns []contract.Notification
		if err := e.Store.List(e.ctx, "notifications", &ns); err != nil {
			t.Fatal(err)
		}
		return ns
	}

	first := run("completed")
	ns := notices()
	if len(ns) != 1 || ns[0].ResourceID != first.ID {
		t.Fatalf("first success notification missing: %+v", ns)
	}
	original := ns[0]
	if err := e.ReadNotifications(original.ID); err != nil {
		t.Fatal(err)
	}
	run("completed")
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	open()
	run("completed")
	ns = notices()
	if len(ns) != 1 || ns[0].ID != original.ID || !ns[0].Read || ns[0].ResourceID != first.ID || ns[0].CreatedAt != original.CreatedAt {
		t.Fatalf("repeated success changed the original notification: %+v", ns)
	}

	fail.Store(true)
	failed := []contract.Task{run("failed"), run("failed")}
	ns = notices()
	if len(ns) != 3 {
		t.Fatalf("each failure must add a notification: %+v", ns)
	}
	for _, task := range failed {
		found := false
		for _, n := range ns {
			if n.ResourceID == task.ID && strings.Contains(n.Body, "sync unavailable") && !n.Read {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing failure notification for %s", task.ID)
		}
	}
	fail.Store(false)
	run("completed")
	if ns = notices(); len(ns) != 3 {
		t.Fatalf("recovery duplicated the success notification: %+v", ns)
	}
	var tasks []contract.Task
	if err := e.Store.List(e.ctx, "tasks", &tasks); err != nil || len(tasks) != 6 {
		t.Fatalf("sync task history was lost: %d tasks, %v", len(tasks), err)
	}
}

func TestPartialSyncFailuresAlwaysNotify(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/sync" {
			var in contract.SyncPush
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if in.Skill.Name == "failing-skill" {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": "push failed"}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": contract.SyncRecord{Skill: in.Skill, Revision: 1}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer server.Close()
	e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	e.Cloud.Configure(server.URL, "isolated-token")
	for _, name := range []string{"successful-skill", "failing-skill"} {
		s := demo.Skills()[0]
		s.ID, s.Name = name, name
		if _, err := e.SaveSkill(s); err != nil {
			t.Fatal(err)
		}
	}
	// Include a success notice from an older client to verify backwards compatibility.
	e.localNotice("sync", "同步 Skills 到云端", "completed ", "old-task")
	for i := 0; i < 2; i++ {
		task, err := e.QueueSync()
		if err != nil {
			t.Fatal(err)
		}
		if done := waitTask(t, e, task.ID); done.Status != "partial" {
			t.Fatalf("expected partial failure: %+v", done)
		}
	}
	var ns []contract.Notification
	if err := e.Store.List(e.ctx, "notifications", &ns); err != nil || len(ns) != 3 {
		t.Fatalf("partial failures must each notify: %+v, %v", ns, err)
	}
	partial := 0
	for _, n := range ns {
		if strings.HasPrefix(n.Body, "partial ") {
			partial++
		}
	}
	if partial != 2 {
		t.Fatalf("expected two partial failure notices: %+v", ns)
	}
	for _, id := range []string{"successful-skill", "failing-skill"} {
		if err := e.Store.Delete(e.ctx, "skills", id); err != nil {
			t.Fatal(err)
		}
	}
	task, err := e.QueueSync()
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, task.ID); done.Status != "completed" {
		t.Fatalf("expected successful recovery: %+v", done)
	}
	if err := e.Store.List(e.ctx, "notifications", &ns); err != nil || len(ns) != 3 {
		t.Fatalf("existing success notification was duplicated: %+v, %v", ns, err)
	}
}
