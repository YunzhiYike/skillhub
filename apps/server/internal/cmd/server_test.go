package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"skillhub/contract"
	"skillhub/internal/demo"
)

func TestCloudWorkflowIsolationModerationAndEvents(t *testing.T) {
	ctx := context.Background()
	cfg := Config{Addr: "127.0.0.1:0", DataDir: t.TempDir(), AdminEmail: "admin@example.test", AdminPassword: "administrator-test-password"}
	s, e := New(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.HTTP.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if e = s.Close(ctx); e != nil {
			t.Error(e)
		}
	}()
	base := fmt.Sprintf("http://127.0.0.1:%d", s.HTTP.GetListenedPort())
	request := func(method, path, token string, in, out any, want int) {
		t.Helper()
		var body bytes.Buffer
		if in != nil {
			if e := json.NewEncoder(&body).Encode(in); e != nil {
				t.Fatal(e)
			}
		}
		req, e := http.NewRequest(method, base+"/api/v1"+path, &body)
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		r, e := http.DefaultClient.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		var raw struct {
			Data  json.RawMessage `json:"data"`
			Error any             `json:"error"`
		}
		if e = json.NewDecoder(r.Body).Decode(&raw); e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d error=%v", method, path, r.StatusCode, want, raw.Error)
		}
		if out != nil {
			if e = json.Unmarshal(raw.Data, out); e != nil {
				t.Fatalf("decode %s: %v body=%s", path, e, raw.Data)
			}
		}
	}
	var admin, a, b contract.Auth
	request("POST", "/auth/login", "", contract.Credentials{Email: cfg.AdminEmail, Password: cfg.AdminPassword}, &admin, 200)
	request("POST", "/auth/register", "", contract.Credentials{Email: "alice@example.test", Password: "alice-long-password", Name: "Alice"}, &a, 200)
	request("POST", "/auth/register", "", contract.Credentials{Email: "bob@example.test", Password: "bob-long-password", Name: "Bob"}, &b, 200)
	var catalog []contract.Skill
	request("GET", "/marketplace", "", nil, &catalog, 200)
	if len(catalog) != 0 {
		t.Fatal("unexpected public content")
	}
	skill := demo.Skills()[0]
	skill.Name = "👩🏽‍💻中文技能🚀"
	var pushed contract.SyncRecord
	request("POST", "/sync", a.Token, contract.SyncPush{Skill: skill, ExpectedRevision: 0}, &pushed, 200)
	if pushed.Revision != 1 {
		t.Fatal("wrong revision")
	}
	var remote []contract.SyncRecord
	request("GET", "/sync", b.Token, nil, &remote, 200)
	if len(remote) != 0 {
		t.Fatal("private content leaked to another user")
	}
	changed := skill
	changed.Files = append([]contract.File(nil), skill.Files...)
	changed.Files[0].Content += "\nmodified"
	request("POST", "/sync", a.Token, contract.SyncPush{Skill: changed, ExpectedRevision: 0}, nil, 409)
	request("POST", "/sync", a.Token, contract.SyncPush{Skill: skill, ExpectedRevision: 0}, &pushed, 200)
	if pushed.Revision != 1 {
		t.Fatal("duplicate push was not idempotent")
	}
	var publication contract.Publication
	request("POST", "/publications", a.Token, map[string]any{"skill": skill}, &publication, 200)
	request("GET", "/marketplace", "", nil, &catalog, 200)
	if len(catalog) != 0 {
		t.Fatal("unreviewed content publicly visible")
	}
	request("POST", "/admin/reviews", a.Token, map[string]string{"id": publication.ID, "status": "approved"}, nil, 403)
	request("POST", "/admin/reviews", admin.Token, map[string]string{"id": publication.ID, "status": "approved"}, nil, 200)
	request("GET", "/marketplace", "", nil, &catalog, 200)
	if len(catalog) != 1 {
		t.Fatalf("approved version not visible: %d", len(catalog))
	}
	var acquired contract.Skill
	request("POST", "/marketplace/acquire", "", map[string]string{"id": publication.ID}, &acquired, 200)
	if acquired.Files[0].Content != skill.Files[0].Content {
		t.Fatal("published files differ from reviewed snapshot")
	}
	request("POST", "/marketplace/subscribe", b.Token, map[string]any{"id": publication.ID, "enabled": true}, nil, 200)
	changed.Version = "1.4.3"
	request("POST", "/publications", a.Token, map[string]any{"skill": changed}, &publication, 200)
	request("GET", "/marketplace", "", nil, &catalog, 200)
	if catalog[0].Version != "1.4.2" {
		t.Fatal("pending update replaced published version")
	}
	request("POST", "/admin/reviews", admin.Token, map[string]string{"id": publication.ID, "status": "approved"}, nil, 200)
	var notices []contract.Notification
	request("GET", "/notifications", b.Token, nil, &notices, 200)
	if len(notices) != 1 || notices[0].Kind != "update" {
		t.Fatal("subscriber update notification missing")
	}
	wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+b.Token)
	ws, _, e := websocket.Dial(wctx, strings.Replace(base, "http:", "ws:", 1)+"/api/v1/events", &websocket.DialOptions{HTTPHeader: headers})
	if e != nil {
		t.Fatal(e)
	}
	defer ws.CloseNow()
	request("POST", "/admin/announcements", admin.Token, map[string]string{"title": "Test announcement", "body": "Persisted and pushed"}, nil, 200)
	found := false
	for i := 0; i < 4; i++ {
		var ev contract.Event
		if e = wsjson.Read(wctx, ws, &ev); e != nil {
			t.Fatal(e)
		}
		if ev.Type == "announcement" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("announcement not pushed")
	}
	request("POST", "/auth/logout", b.Token, nil, nil, 200)
	request("GET", "/notifications", b.Token, nil, nil, 401)
	request("POST", "/admin/reviews", admin.Token, map[string]string{"id": publication.ID, "status": "withdrawn", "reason": "test takedown"}, nil, 200)
}
