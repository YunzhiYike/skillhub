package projectscan

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"skillhub/contract"
)

func TestMCPDiscoverySearchReadAndBoundaries(t *testing.T) {
	ctx := context.Background()
	files := []contract.ProjectEvidence{
		{Path: "AGENTS.md", Kind: "规范", Content: "# Rules\nUse strict typing.\n"},
		{Path: "apps/web/package.json", Kind: "依赖清单", Content: `{"dependencies":{"vue":"3"}}`},
	}
	r, err := NewRetrieval(ctx, files)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	tools, err := r.Tools(ctx)
	if err != nil || len(tools) != 3 {
		t.Fatalf("MCP discovery failed: %+v, %v", tools, err)
	}
	list, err := r.Call(ctx, "list_project_directory", `{"path":"."}`)
	if err != nil || !strings.Contains(list, "apps/") || strings.Contains(list, "strict typing") {
		t.Fatalf("invalid listing %s, %v", list, err)
	}
	found, err := r.Call(ctx, "search_project", `{"query":"typing"}`)
	if err != nil || !strings.Contains(found, "Use strict typing") {
		t.Fatalf("search failed: %s, %v", found, err)
	}
	text, err := r.Call(ctx, "read_project_file", `{"path":"AGENTS.md","startLine":2,"lineCount":1}`)
	if err != nil || !strings.Contains(text, "Use strict typing") || strings.Contains(text, "# Rules") {
		t.Fatalf("line range not honored: %s, %v", text, err)
	}
	for _, p := range []string{"../secret", "/etc/passwd", "C:/secret", "unselected.go"} {
		denied, err := r.Call(ctx, "read_project_file", fmt.Sprintf(`{"path":%q,"startLine":1,"lineCount":10}`, p))
		if err != nil || !strings.Contains(denied, "error") {
			t.Fatalf("outside snapshot accepted: %s, %v", denied, err)
		}
	}
	sources, bytes, trace := r.Stats()
	if len(sources) != 1 || sources[0] != "AGENTS.md" || bytes <= 0 || len(trace) != 7 {
		t.Fatalf("invalid audit: %+v, %d, %d", sources, bytes, len(trace))
	}
	initial := Summary(contract.ProjectScan{ProjectName: "project"}, files)
	if strings.Contains(initial, "strict typing") || strings.Contains(initial, "dependencies") {
		t.Fatal("initial summary included file contents")
	}
}

func TestMCPBudgetAndInvalidToolCalls(t *testing.T) {
	ctx := context.Background()
	r, err := NewRetrieval(ctx, []contract.ProjectEvidence{{Path: "README.md", Content: strings.Repeat("rule content\n", 1000)}})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for i := 0; i < MaxToolCalls+3; i++ {
		result, err := r.Call(ctx, "read_project_file", `{"path":"README.md","startLine":1,"lineCount":60}`)
		if err != nil {
			t.Fatal(err)
		}
		if len(result) > MaxToolReply {
			t.Fatal("reply exceeded per-call budget")
		}
	}
	_, bytes, trace := r.Stats()
	if bytes > MaxToolBytes || len(trace) > MaxToolCalls {
		t.Fatalf("budget exceeded: %d bytes, %d calls", bytes, len(trace))
	}
	if text, _ := r.Call(ctx, "write_file", `{}`); !strings.Contains(text, "error") {
		t.Fatal("non-read tool was accepted")
	}
	if text, _ := r.Call(ctx, "read_project_file", `not-json`); !strings.Contains(text, "error") {
		t.Fatal("invalid arguments accepted")
	}
}
