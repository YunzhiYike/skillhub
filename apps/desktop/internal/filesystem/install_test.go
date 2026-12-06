package filesystem_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillhub/apps/desktop/internal/filesystem"
	"skillhub/internal/bundle"
	"skillhub/internal/demo"
)

func TestEmojiInstallAndBackupPaths(t *testing.T) {
	for _, name := range []string{"👩🏽‍💻代码助手", "*️⃣技能", strings.Repeat("🚀", 64)} {
		t.Run(name, func(t *testing.T) {
			s := demo.Skills()[0]
			s.Name = name
			base := t.TempDir()
			rel := filepath.Join(".agents", "skills", bundle.DirectoryName(name))
			target := filepath.Join(base, rel)
			if err := os.MkdirAll(target, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(target, "original.txt"), []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			in, err := filesystem.Install(base, filepath.ToSlash(rel), s, true)
			if err != nil {
				t.Fatal(err)
			}
			if in.Name != name {
				t.Fatal("display name was changed")
			}
			if err := filesystem.Verify(in); err != nil {
				t.Fatal(err)
			}
			if err := filesystem.Uninstall(in); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(target, "original.txt")); err != nil || string(data) != "original" {
				t.Fatalf("original folder was not restored: %v", err)
			}
		})
	}
}

func TestInstallBackupRestoreAndModifiedProtection(t *testing.T) {
	base := t.TempDir()
	s := demo.Skills()[0]
	target := filepath.Join(base, ".agents", "skills", s.Name)
	if e := os.MkdirAll(target, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(target, "original.txt"), []byte("keep me"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := filesystem.Install(base, ".agents/skills/"+s.Name, s, false); e == nil {
		t.Fatal("overwrote without confirmation")
	}
	in, e := filesystem.Install(base, ".agents/skills/"+s.Name, s, true)
	if e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(target, "SKILL.md")); e != nil || len(b) == 0 {
		t.Fatalf("file missing: %v", e)
	}
	if e = filesystem.Uninstall(in); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(target, "original.txt")); e != nil || string(b) != "keep me" {
		t.Fatalf("backup not restored: %v", e)
	}
	in, e = filesystem.Install(base, ".agents/skills/"+s.Name, s, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(target, "SKILL.md"), []byte("user modification"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = filesystem.Uninstall(in); e == nil {
		t.Fatal("removed user modified content")
	}
	if b, e := os.ReadFile(filepath.Join(target, "SKILL.md")); e != nil || string(b) != "user modification" {
		t.Fatal("modified content lost")
	}
}
func TestInstallCannotEscapeThroughSymlink(t *testing.T) {
	base := t.TempDir()
	outside := t.TempDir()
	if e := os.Symlink(outside, filepath.Join(base, "escape")); e != nil {
		t.Fatal(e)
	}
	if _, e := filesystem.Install(base, "escape/code-review", demo.Skills()[0], false); e == nil {
		t.Fatal("followed symlink outside authorized project")
	}
	entries, e := os.ReadDir(outside)
	if e != nil {
		t.Fatal(e)
	}
	if len(entries) > 0 {
		t.Fatal("outside directory modified")
	}
}
