package application

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"skillhub/apps/desktop/internal/llm"
	"skillhub/contract"
)

func TestProjectScanGenerateAndSaveRules(t *testing.T) {
	projectDir := t.TempDir()
	dataDir := t.TempDir()
	for p, text := range map[string]string{
		"AGENTS.md":    "# Existing rules\nUse clear names and test changed code.\n",
		"package.json": `{"dependencies":{"vue":"^3.5.0"},"scripts":{"test":"vitest run"}}`,
		"private.md":   "not selected context",
		".env":         "SECRET=must-never-be-sent",
	} {
		if err := os.WriteFile(filepath.Join(projectDir, p), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Tools      []llm.ToolDefinition `json:"tools"`
			ToolChoice string               `json:"tool_choice"`
			Messages   []struct {
				Role       string `json:"role"`
				ToolCallID string `json:"tool_call_id"`
				Content    string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		if len(request.Tools) != 3 {
			t.Error("MCP tools were not advertised")
		}
		input := request.Messages[1].Content
		if strings.Contains(input, "Use clear names") || strings.Contains(input, "must-never-be-sent") || strings.Contains(input, "not selected context") || strings.Contains(input, projectDir) {
			t.Errorf("generation context not scoped correctly: %s", input)
		}
		if !strings.Contains(request.Messages[0].Content, "待确认") || !strings.Contains(request.Messages[0].Content, "模块") {
			t.Error("prompt missing evidence constraints")
		}
		if len(request.Messages) == 2 {
			if request.ToolChoice != "required" {
				t.Error("initial MCP retrieval was not required")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"usage": map[string]int{"prompt_tokens": 300, "completion_tokens": 20}, "choices": []any{map[string]any{"finish_reason": "tool_calls", "message": map[string]any{"role": "assistant", "content": nil, "tool_calls": []any{map[string]any{"id": "read1", "type": "function", "function": map[string]string{"name": "read_project_file", "arguments": `{"path":"AGENTS.md","startLine":1,"lineCount":20}`}}}}}}})
			return
		}
		last := request.Messages[len(request.Messages)-1]
		if last.Role != "tool" || last.ToolCallID != "read1" || !strings.Contains(last.Content, "Use clear names") {
			t.Errorf("MCP result not relayed to model: %+v", last)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": "---\nname: project-rules\ndescription: project conventions\n---\n\n# 工程规范\n\n- 使用清晰命名（AGENTS.md）。\n"}}}})
	}))
	defer server.Close()
	vault := &aiTestVault{keys: map[string]string{}}
	e, err := Open(context.Background(), dataDir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = e.Close() }()
	p, err := e.SaveProject(contract.Project{Name: "temporary-project", Path: projectDir})
	if err != nil {
		t.Fatal(err)
	}
	task, err := e.QueueProjectScan(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, task.ID); done.Status != "completed" {
		t.Fatalf("scan failed: %+v", done)
	}
	state, err := e.ProjectScanState(task.ID)
	if err != nil || state.Scan == nil || len(state.Scan.Files) == 0 {
		t.Fatalf("scan missing: %+v, %v", state, err)
	}
	if err := e.SaveAIConfig(llm.ConfigInput{Provider: "openai", BaseURL: server.URL, Model: "test-model", APIKey: "test-key"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.QueueProjectRules(contract.ProjectRulesRequest{ScanID: task.ID, Provider: "openai", Paths: []string{"../../outside"}}); err == nil {
		t.Fatal("unscanned file accepted")
	}
	generated, err := e.QueueProjectRules(contract.ProjectRulesRequest{ScanID: task.ID, Provider: "openai", Paths: []string{"AGENTS.md"}, Instruction: "注重模块边界"})
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, generated.ID); done.Status != "completed" {
		t.Fatalf("generation failed: %+v", done)
	}
	rules, err := e.ProjectRulesState(generated.ID)
	if err != nil || rules.Result == nil || len(rules.Result.Sources) != 1 {
		t.Fatalf("rules missing: %+v, %v", rules, err)
	}
	if rules.Result.ModelRounds != 2 || rules.Result.RetrievalBytes <= 0 || len(rules.Result.ToolTrace) != 1 || rules.Result.PromptTokens != 300 {
		t.Fatalf("retrieval metrics missing: %+v", rules.Result)
	}
	var skills []contract.Skill
	if err := e.Store.List(e.ctx, "skills", &skills); err != nil || len(skills) != 0 {
		t.Fatal("generation automatically saved a Skill")
	}
	saved, err := e.SaveProjectRules(generated.ID, "项目工程规范", rules.Result.Content)
	if err != nil {
		t.Fatal(err)
	}
	second, err := e.SaveProjectRules(generated.ID, "项目工程规范", rules.Result.Content+"\n- 补充约定。\n")
	if err != nil || second.ID != saved.ID {
		t.Fatal("duplicate result duplicated the Skill", err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	e, err = Open(context.Background(), dataDir, false, nil, vault)
	if err != nil {
		t.Fatal(err)
	}
	if state, err = e.ProjectScanState(task.ID); err != nil || state.Scan == nil {
		t.Fatal("scan did not persist", err)
	}
	if rules, err = e.ProjectRulesState(generated.ID); err != nil || rules.Result == nil {
		t.Fatal("result did not persist", err)
	}
	if err := e.Store.List(e.ctx, "skills", &skills); err != nil || len(skills) != 1 {
		t.Fatal("saved Skill missing", err)
	}
	entries, err := os.ReadDir(projectDir)
	if err != nil || len(entries) != 4 {
		t.Fatal("scanning or generation wrote to project", err)
	}
}

func TestProjectRetrievalRequiresToolSupportAndStopsAtRoundLimit(t *testing.T) {
	for _, mode := range []string{"unsupported", "ignores-tools", "never-finishes"} {
		t.Run(mode, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				var request struct {
					ToolChoice string        `json:"tool_choice"`
					Messages   []llm.Message `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
					return
				}
				if len(request.Messages) < 2 || strings.Contains(request.Messages[1].Content, "PRIVATE_PROJECT_BODY") {
					t.Error("file body was sent initially")
				}
				if mode == "unsupported" {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"error":{"message":"unsupported tools"}}`))
					return
				}
				if mode == "ignores-tools" {
					_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": "# Guessed rules"}}}})
					return
				}
				if calls.Load() == 5 && request.ToolChoice != "none" {
					t.Error("last round still allowed retrieval")
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "tool_calls", "message": map[string]any{"role": "assistant", "content": nil, "tool_calls": []any{map[string]any{"id": "read", "type": "function", "function": map[string]string{"name": "read_project_file", "arguments": `{"path":"AGENTS.md","startLine":1,"lineCount":10}`}}}}}}})
			}))
			defer server.Close()
			e, err := Open(context.Background(), t.TempDir(), false, nil, &aiTestVault{keys: map[string]string{}})
			if err != nil {
				t.Fatal(err)
			}
			defer e.Close()
			p, err := e.SaveProject(contract.Project{Name: "test-project", Path: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			report := contract.ProjectScan{ID: "test-scan", ProjectID: p.ID, ProjectName: p.Name, Files: []contract.ProjectEvidence{{Path: "AGENTS.md", Content: "PRIVATE_PROJECT_BODY"}}}
			if err := e.Store.Put(e.ctx, "project-scans", report.ID, report); err != nil {
				t.Fatal(err)
			}
			if err := e.SaveAIConfig(llm.ConfigInput{Provider: "openai", BaseURL: server.URL, Model: "test", APIKey: "test"}); err != nil {
				t.Fatal(err)
			}
			queued, err := e.QueueProjectRules(contract.ProjectRulesRequest{ScanID: report.ID, Provider: "openai", Paths: []string{"AGENTS.md"}})
			if err != nil {
				t.Fatal(err)
			}
			done := waitTask(t, e, queued.ID)
			if done.Status != "failed" || calls.Load() > 5 {
				t.Fatalf("retrieval did not fail within budget: %+v, %d requests", done, calls.Load())
			}
			if mode != "never-finishes" && calls.Load() != 1 {
				t.Fatal("unsupported interface retried with whole file")
			}
		})
	}
}
