package startup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManagedSectionsPreserveUserTextAndOtherSkills(t *testing.T) {
	file := filepath.Join(t.TempDir(), "AGENTS.md")
	user := "# Personal rules\r\nKeep this unchanged.\r\n"
	if err := os.WriteFile(file, []byte(user), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := Prepare(file, "first", "First skill body", "", Budget("codex"))
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Apply(); err != nil {
		t.Fatal(err)
	}
	second, err := Prepare(file, "second", "Second skill body", "", Budget("codex"))
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Apply(); err != nil {
		t.Fatal(err)
	}
	update, err := Prepare(file, "first", "Updated first skill", first.Hash, Budget("codex"))
	if err != nil {
		t.Fatal(err)
	}
	if err := update.Apply(); err != nil {
		t.Fatal(err)
	}
	if err := Verify(file, "first", update.Hash); err != nil {
		t.Fatal(err)
	}
	remove, err := Prepare(file, "first", "", update.Hash, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := remove.Apply(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(file)
	if !strings.HasPrefix(string(data), user) || strings.Contains(string(data), "Updated first skill") || !strings.Contains(string(data), "Second skill body") {
		t.Fatal("unrelated content lost")
	}
	if err := remove.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := Verify(file, "first", update.Hash); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(file), ".skillhub-startup-backups"))
	if err != nil || len(entries) < 4 {
		t.Fatalf("missing recoverable backups: %v", err)
	}
}

func TestRuleConflictsLimitsAndSymlinks(t *testing.T) {
	file := filepath.Join(t.TempDir(), "AGENTS.md")
	change, err := Prepare(file, "skill", "Original", "", Budget("codex"))
	if err != nil {
		t.Fatal(err)
	}
	if err := change.Apply(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(file)
	if err := os.WriteFile(file, []byte(strings.Replace(string(data), "Original", "Personal edit", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepare(file, "skill", "Overwrite", change.Hash, Budget("codex")); err == nil {
		t.Fatal("overwrote edited block")
	}
	if _, err := Prepare(file, "other", strings.Repeat("X", 25<<10), "", Budget("codex")); err == nil {
		t.Fatal("accepted truncated startup context")
	}
	staged, err := Prepare(file, "other", "New", "", Budget("codex"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("Concurrent edit"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := staged.Apply(); err == nil {
		t.Fatal("lost concurrent edit")
	}
	link := filepath.Join(t.TempDir(), "linked.md")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepare(link, "skill", "Overwrite", "", 0); err == nil {
		t.Fatal("followed instruction file symlink")
	}
}

func TestRollbackPreservesLaterUnrelatedEdits(t *testing.T) {
	file := filepath.Join(t.TempDir(), "CLAUDE.md")
	change, err := Prepare(file, "skill", "Skill body", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := change.Apply(); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("\n# Added by user\n")
	_ = f.Close()
	if err := change.Rollback(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(file)
	if strings.Contains(string(data), "Skill body") || !strings.Contains(string(data), "Added by user") {
		t.Fatal("rollback overwrote user content")
	}
}
