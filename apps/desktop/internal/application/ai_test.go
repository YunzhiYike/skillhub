package application

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"skillhub/apps/desktop/internal/llm"
	"skillhub/apps/desktop/internal/repository"
	"skillhub/contract"
	"skillhub/internal/demo"
)

type aiTestVault struct {
	mu   sync.Mutex
	keys map[string]string
}

func (v *aiTestVault) Get(account string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.keys[account], nil
}
func (v *aiTestVault) Set(account, key string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.keys[account] = key
	return nil
}
func (v *aiTestVault) Delete(account string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.keys, account)
	return nil
}

func TestAIConfigVaultIsolationAndPersistence(t *testing.T) {
	dir := t.TempDir()
	vault := &aiTestVault{keys: map[string]string{}}
	e, err := Open(context.Background(), dir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = e.Close() }()
	for _, c := range llm.Defaults() {
		if err := e.SaveAIConfig(llm.ConfigInput{Provider: c.Provider, BaseURL: c.BaseURL, Model: c.Model, APIKey: "private-" + c.Provider}); err != nil {
			t.Fatal(err)
		}
	}
	configs, err := e.AIConfigs()
	if err != nil || len(configs) != 3 {
		t.Fatalf("missing providers: %+v, %v", configs, err)
	}
	for _, c := range configs {
		if !c.HasKey {
			t.Fatalf("provider key missing: %s", c.Provider)
		}
	}
	rows, err := e.Store.DB.GetAll(e.ctx, "SELECT data FROM records")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if strings.Contains(row["data"].String(), "private-") {
			t.Fatal("API key leaked into database")
		}
	}
	serialized, _ := json.Marshal(configs)
	if strings.Contains(string(serialized), "private-") {
		t.Fatal("API key returned to frontend")
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	e, err = Open(context.Background(), dir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	c := configs[0]
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: c.Provider, BaseURL: c.BaseURL, Model: "custom-model"}); err != nil {
		t.Fatal(err)
	}
	updated, _ := e.AIConfigs()
	if !updated[0].HasKey || updated[0].Model != "custom-model" {
		t.Fatal("blank key did not preserve credential")
	}
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: c.Provider, BaseURL: "https://other.example/v1", Model: "custom"}); err == nil {
		t.Fatal("saving a new endpoint without its key succeeded")
	}
	updated, _ = e.AIConfigs()
	if !updated[0].HasKey || updated[0].BaseURL != c.BaseURL {
		t.Fatal("incomplete configuration replaced the working endpoint")
	}
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: c.Provider, BaseURL: c.BaseURL, Model: c.Model, ClearKey: true}); err != nil {
		t.Fatal(err)
	}
	updated, _ = e.AIConfigs()
	if updated[0].HasKey || !updated[1].HasKey || !updated[2].HasKey {
		t.Fatal("clearing one key affected other providers")
	}
}

type aiUnreadableVault struct{ aiTestVault }

func (*aiUnreadableVault) Get(string) (string, error) { return "", errors.New("vault unavailable") }

func TestAIConfigMissingAndUnreadableCredentials(t *testing.T) {
	e, err := Open(context.Background(), t.TempDir(), false, nil, &aiTestVault{keys: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	c := llm.Defaults()[0]
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: c.Provider, BaseURL: c.BaseURL, Model: c.Model}); err == nil || !strings.Contains(err.Error(), "API Key") {
		t.Fatalf("missing key was not explained: %v", err)
	}
	var saved contract.AIConfig
	if err := e.Store.Get(e.ctx, "ai-config", c.Provider, &saved); !errors.Is(err, repository.ErrNotFound) {
		t.Fatal("incomplete configuration was persisted")
	}
	// Simulate the incomplete metadata written by older versions.
	if err := e.Store.Put(e.ctx, "ai-config", c.Provider, c); err != nil {
		t.Fatal(err)
	}
	configs, err := e.AIConfigs()
	if err != nil || configs[0].HasKey {
		t.Fatalf("missing credential incorrectly marked configured: %+v, %v", configs, err)
	}
	e.Vault = &aiUnreadableVault{aiTestVault{keys: map[string]string{}}}
	if _, err := e.AIConfigs(); err == nil {
		t.Fatal("credential read error was disguised as unconfigured")
	}
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: c.Provider, BaseURL: c.BaseURL, Model: c.Model, APIKey: "test-key"}); err == nil || !strings.Contains(err.Error(), "写入后") {
		t.Fatalf("unreadable credential reported success: %v", err)
	}
}

func TestAIOptimizationPersistsResultWithoutEditingSkill(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if len(body.Messages) != 2 || body.Messages[1].Content != "only this selection" || !strings.Contains(body.Messages[0].Content, "精简") {
			t.Errorf("selection or instruction incorrect: %+v", body)
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"optimized selection"}}]}`))
	}))
	defer server.Close()
	dir := t.TempDir()
	vault := &aiTestVault{keys: map[string]string{}}
	e, err := Open(context.Background(), dir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = e.Close() }()
	skill, err := e.SaveSkill(demo.Skills()[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: "openai", BaseURL: server.URL, Model: "test-model", APIKey: "test-key"}); err != nil {
		t.Fatal(err)
	}
	task, err := e.QueueAIOptimization(contract.AIOptimizationRequest{Provider: "openai", FilePath: "SKILL.md", Scope: "selection", Content: "only this selection", Instruction: "精简"})
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, task.ID); done.Status != "completed" {
		t.Fatalf("AI task failed: %+v", done)
	}
	state, err := e.AIOptimizationState(task.ID)
	if err != nil || state.Result == nil || state.Result.Content != "optimized selection" || state.Result.Original != "only this selection" {
		t.Fatalf("result missing: %+v, %v", state, err)
	}
	var stored contract.Skill
	if err := e.Store.Get(e.ctx, "skills", skill.ID, &stored); err != nil || stored.Hash != skill.Hash {
		t.Fatal("AI generation changed saved Skill")
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	e, err = Open(context.Background(), dir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	if state, err = e.AIOptimizationState(task.ID); err != nil || state.Result == nil {
		t.Fatal("AI result did not survive restart", err)
	}
}

func TestInterruptedAITaskRequiresManualRetry(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.Open(context.Background(), filepath.Join(dir, "local.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(context.Background(), "tasks", "interrupted-ai", contract.Task{ID: "interrupted-ai", Kind: "ai-optimize", Status: "running"}); err != nil {
		t.Fatal(err)
	}
	_ = store.Close(context.Background())
	e, err := Open(context.Background(), dir, false, nil, &aiTestVault{keys: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	state, err := e.AIOptimizationState("interrupted-ai")
	if err != nil || state.Task.Status != "failed" || !strings.Contains(state.Task.Error, "手动重试") {
		t.Fatalf("interrupted request replayed: %+v, %v", state, err)
	}
	_, err = e.QueueAIOptimization(contract.AIOptimizationRequest{Provider: "openai", FilePath: "SKILL.md", Scope: "selection", Content: "text"})
	if err == nil {
		t.Fatal("request without credentials was accepted")
	}
}

func TestAIOptimizationFailureRetryAndCancellation(t *testing.T) {
	var mode atomic.Int32
	started := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		switch mode.Load() {
		case 0:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"test-secret must never be persisted"}}`))
		case 1:
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"optimized"}}]}`))
		case 2:
			started <- struct{}{}
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		}
	}))
	defer server.Close()
	e, err := Open(context.Background(), t.TempDir(), false, nil, &aiTestVault{keys: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: "openai", BaseURL: server.URL, Model: "test-model", APIKey: "test-secret"}); err != nil {
		t.Fatal(err)
	}
	request := contract.AIOptimizationRequest{Provider: "openai", Scope: "file", FilePath: "SKILL.md", Content: "original"}
	task, err := e.QueueAIOptimization(request)
	if err != nil {
		t.Fatal(err)
	}
	failed := waitTask(t, e, task.ID)
	if failed.Status != "failed" || !strings.Contains(failed.Error, "429") || strings.Contains(failed.Error, "test-secret") {
		t.Fatalf("incorrect failure: %+v", failed)
	}
	mode.Store(1)
	if err := e.RetryTask(task.ID); err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, task.ID); done.Status != "completed" {
		t.Fatalf("retry failed: %+v", done)
	}
	mode.Store(2)
	task, err = e.QueueAIOptimization(request)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("AI task did not start")
	}
	if err := e.CancelTask(task.ID); err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, task.ID); done.Status != "cancelled" {
		t.Fatalf("cancellation failed: %+v", done)
	}
	if state, err := e.AIOptimizationState(task.ID); err != nil || state.Result != nil {
		t.Fatalf("cancelled request returned a result: %+v, %v", state, err)
	}
}
