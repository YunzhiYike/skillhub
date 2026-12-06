package application

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"skillhub/contract"
	"skillhub/internal/demo"
)

func TestMarketplaceUpdatePreservesIdentityAndLocalEdits(t *testing.T) {
	var mu sync.Mutex
	remote := demo.Skills()[0]
	remote.ID = "publication-one"
	remote.Source = "marketplace"
	remote.UpstreamID = "publisher:original-skill"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": remote})
	}))
	defer server.Close()
	e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	e.Cloud.Configure(server.URL, "")
	first, err := e.Acquire(remote.ID)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	remote.ID = "publication-two"
	remote.Version = "1.5.0"
	remote.Files[0].Content += "\nUpstream update"
	mu.Unlock()
	updated, err := e.Acquire("publication-two")
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != first.ID || updated.Version != "1.5.0" {
		t.Fatal("upstream update duplicated the local skill")
	}
	snapshot, err := e.Snapshot()
	if err != nil || len(snapshot.Skills) != 1 {
		t.Fatal("unexpected local skill count")
	}
	updated.Files[0].Content += "\nPersonal change"
	edited, err := e.SaveSkill(updated)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	remote.ID = "publication-three"
	remote.Version = "1.6.0"
	mu.Unlock()
	if _, err = e.Acquire("publication-three"); err == nil {
		t.Fatal("upstream update overwrote a local modification")
	}
	snapshot, err = e.Snapshot()
	if err != nil || snapshot.Skills[0].Hash != edited.Hash {
		t.Fatal("local edits were lost")
	}
}

func TestAccountCacheIsolationAndExpiredLogout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(401)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": "expired"}})
	}))
	defer server.Close()
	e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, user := range []string{"alice", "bob"} {
		n := contract.Notification{ID: "notice-" + user, Title: user}
		if err = e.Store.Put(e.ctx, "cloud-notifications-"+user, n.ID, n); err != nil {
			t.Fatal(err)
		}
	}
	e.mu.Lock()
	e.user = &contract.User{ID: "alice"}
	e.mu.Unlock()
	s, err := e.Snapshot()
	if err != nil || len(s.Notifications) != 1 || s.Notifications[0].Title != "alice" {
		t.Fatal("cloud notification cache leaked across accounts")
	}
	e.Cloud.Configure(server.URL, "expired-token")
	if err = e.Logout(); err != nil {
		t.Fatal("expired sessions prevented local logout", err)
	}
	s, err = e.Snapshot()
	if err != nil || s.User != nil || len(s.Notifications) != 0 {
		t.Fatal("logout did not clear private cloud view")
	}
}
