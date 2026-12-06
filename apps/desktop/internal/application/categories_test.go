package application

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillhub/contract"
)

func TestChineseSkillImportExportAndPersistentCategories(t *testing.T) {
	dir := t.TempDir()
	e, err := Open(context.Background(), dir, false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := e.Snapshot()
	if err != nil || len(snapshot.Skills) != 0 || len(snapshot.Projects) != 0 {
		t.Fatalf("new workspace should be empty: %v", err)
	}
	for _, name := range []string{"中文分类", "中文分类", "空分类"} {
		if _, err = e.CreateCategory(name); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{" ", "分类\n名称", strings.Repeat("中", 33)} {
		if _, err = e.CreateCategory(name); err == nil {
			t.Fatalf("invalid category accepted: %q", name)
		}
	}
	skill, err := e.SaveSkill(contract.Skill{Name: "🚀中文技能👩🏽‍💻", Category: "中文分类", Description: "中文描述", Version: "1.0.0", Files: []contract.File{{Path: "SKILL.md", Content: "---\nname: 🚀中文技能👩🏽‍💻\ndescription: 中文描述\n---\n\n# 中文技能\n"}}})
	if err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "中文技能.zip")
	if err = e.Export(skill.ID, archive); err != nil {
		t.Fatal(err)
	}
	imported, err := e.Import(archive)
	if err != nil || imported.Name != skill.Name {
		t.Fatalf("Chinese ZIP import failed: %v", err)
	}
	if err = e.Close(); err != nil {
		t.Fatal(err)
	}
	e, err = Open(context.Background(), dir, false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	snapshot, err = e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(snapshot.Categories, "中文分类") || !slices.Contains(snapshot.Categories, "空分类") {
		t.Fatal("custom categories did not persist")
	}
	count := 0
	for _, category := range snapshot.Categories {
		if category == "中文分类" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("duplicate categories")
	}
}
