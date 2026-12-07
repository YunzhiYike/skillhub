package projectscan

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillhub/contract"
)

func fixture(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, content := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMonorepoScanUsesLibrariesAndReviewedEvidence(t *testing.T) {
	dir := t.TempDir()
	fixture(t, dir, map[string]string{
		".gitignore":                 "ignored/\n*.skip\n!keep.skip\n/root-only.md\n",
		".skillhubignore":            "private-docs/\n",
		"AGENTS.md":                  "# Rules\nRespect backend/frontend boundaries.\n",
		"README.md":                  "# Project\napi_key = \"must-not-leak\"\n",
		"Makefile":                   "check:\n\tgo test ./...\n.PHONY: check\n",
		"apps/backend/go.mod":        "module sample\n\ngo 1.26\nrequire github.com/gogf/gf/v2 v2.10.6\n",
		"apps/backend/main.go":       "package main\nfunc main() {}",
		"apps/frontend/package.json": `{"dependencies":{"vue":"^3.5.0"},"devDependencies":{"vite":"^7.0.0","vitest":"^4.0.0"},"scripts":{"test":"vitest run","build":"vite build"}}`,
		"apps/frontend/src/main.ts":  "import { createApp } from 'vue';\ncreateApp({});",
		"apps/frontend/src/App.vue":  "<template><p>Hello</p></template>",
		"apps/frontend/.gitignore":   "generated.md\n*.tmp\n!keep.tmp\n",
		"apps/frontend/generated.md": "NESTED_IGNORE_CONTENT",
		"apps/frontend/local.tmp":    "NESTED_TMP_CONTENT",
		"apps/frontend/keep.tmp":     "keep",
		"apps/frontend/root-only.md": "nested path kept",
		"ignored/README.md":          "IGNORE_CONTENT",
		"private-docs/README.md":     "PRIVATE_DOCS_CONTENT",
		"node_modules/pkg/index.js":  "THIRD_PARTY_CONTENT",
		"dist/main.js":               "BUILD_CONTENT",
		".git/config":                "GIT_CONTENT",
		".env":                       "PASSWORD=ENV_CONTENT",
		"cert.pem":                   "PRIVATE_KEY_CONTENT",
		"root-only.md":               "ROOT_IGNORED_CONTENT",
		"local.skip":                 "SKIP_CONTENT",
		"keep.skip":                  "keep",
	})
	report, err := Scan(context.Background(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(report)
	for _, secret := range []string{"must-not-leak", "NESTED_IGNORE_CONTENT", "NESTED_TMP_CONTENT", "IGNORE_CONTENT", "PRIVATE_DOCS_CONTENT", "THIRD_PARTY_CONTENT", "BUILD_CONTENT", "GIT_CONTENT", "ENV_CONTENT", "PRIVATE_KEY_CONTENT", "ROOT_IGNORED_CONTENT", "SKIP_CONTENT"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("excluded content leaked: %s", secret)
		}
	}
	paths := "\n" + strings.Join(report.Paths, "\n") + "\n"
	for _, p := range []string{"apps/frontend/root-only.md", "apps/frontend/keep.tmp", "keep.skip"} {
		if !strings.Contains(paths, "\n"+p+"\n") {
			t.Errorf("re-included path missing: %s", p)
		}
	}
	frameworks := map[string]bool{}
	for _, f := range report.Frameworks {
		frameworks[f.Name] = true
		if f.Evidence == "" {
			t.Fatal("framework lacks evidence")
		}
	}
	for _, name := range []string{"GoFrame", "Vue", "Vite", "Vitest"} {
		if !frameworks[name] {
			t.Errorf("missing framework %s: %+v", name, report.Frameworks)
		}
	}
	languages := map[string]bool{}
	for _, l := range report.Languages {
		languages[l.Name] = true
	}
	if !languages["Go"] || !languages["TypeScript"] || !languages["Vue"] {
		t.Errorf("languages missing: %+v", report.Languages)
	}
	commands := []string{}
	for _, c := range report.Commands {
		commands = append(commands, c.Command)
	}
	if !strings.Contains(strings.Join(commands, "\n"), "npm run test") || !strings.Contains(strings.Join(commands, "\n"), "make check") {
		t.Errorf("commands missing: %+v", report.Commands)
	}
	selected := []contract.ProjectEvidence{}
	for _, f := range report.Files {
		if f.Path == "AGENTS.md" {
			selected = append(selected, f)
		}
	}
	input := Summary(report, selected)
	if !strings.Contains(input, "AGENTS.md") || strings.Contains(input, "Respect backend/frontend boundaries") || strings.Contains(input, "createApp({})") || strings.Contains(input, "npm run test") || strings.Contains(input, dir) {
		t.Fatal("discovery summary included file bodies or unselected evidence")
	}
}

func TestScanBoundsCancellationAndLinks(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	fixture(t, outside, map[string]string{"README.md": "OUTSIDE_CONTENT"})
	fixture(t, dir, map[string]string{"README.md": strings.Repeat("项目规则\n", MaxSnippetBytes), "src/main.go": "package main\n"})
	if err := os.Symlink(outside, filepath.Join(dir, "linked")); err != nil {
		t.Log("symlink creation unavailable on this host:", err)
	}
	report, err := Scan(context.Background(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range report.Files {
		if strings.Contains(f.Content, "OUTSIDE_CONTENT") || strings.HasPrefix(f.Path, "linked/") {
			t.Fatal("followed external symlink")
		}
		if len(f.Content) > MaxSnippetBytes || f.Path == "README.md" && !f.Truncated {
			t.Fatal("snippet limit not enforced")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, dir, nil); err == nil {
		t.Fatal("cancelled scan succeeded")
	}
}

func TestRedaction(t *testing.T) {
	input := "# Guide\napiKey: 'fake-value'\nconst password = 'secret-value';\nAuthorization: Bearer example\nhttps://user:pass@example.org\n-----BEGIN RSA PRIVATE KEY-----\nprivate-content\n-----END RSA PRIVATE KEY-----\n"
	text, redacted := Redact(input)
	if !redacted {
		t.Fatal("no redaction recorded")
	}
	for _, value := range []string{"fake-value", "secret-value", "user:pass", "private-content", "Bearer example"} {
		if strings.Contains(text, value) {
			t.Errorf("sensitive value survived: %s", value)
		}
	}
}

func TestEvidenceBudgetAndOversizedIgnoreFile(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{}
	for i := 0; i < 80; i++ {
		files[fmt.Sprintf("packages/p%d/package.json", i)] = `{"description":"` + strings.Repeat("x", 10000) + `"}`
	}
	fixture(t, dir, files)
	report, err := Scan(context.Background(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, f := range report.Files {
		total += len(f.Content)
	}
	if !report.Limited || len(report.Files) > MaxEvidence || total > MaxContextBytes {
		t.Fatalf("budget not enforced: %d files, %d bytes, limited=%v", len(report.Files), total, report.Limited)
	}
	fixture(t, dir, map[string]string{".gitignore": strings.Repeat("ignored-file\n", 4000)})
	if _, err := Scan(context.Background(), dir, nil); err == nil {
		t.Fatal("oversized ignore rules silently bypassed")
	}
}
