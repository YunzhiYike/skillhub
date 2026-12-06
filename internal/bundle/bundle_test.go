package bundle_test

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillhub/internal/bundle"
	"skillhub/internal/demo"
)

func TestSkillNamesSupportUnicodeAndRejectUnsafeNames(t *testing.T) {
	s := demo.Skills()[0]
	for _, name := range []string{"中文技能", "代码评审-Agent_2", strings.Repeat("中", 64), "code-review", "🚀中文技能", "🤖", "👩🏽‍💻开发助手", "家庭👨‍👩‍👧‍👦", "🇨🇳中文", "键帽1️⃣#️⃣*️⃣", "❤️技能", strings.Repeat("🚀", 64)} {
		s.Name = name
		if err := bundle.Validate(s); err != nil {
			t.Errorf("valid name %q rejected: %v", name, err)
		}
	}
	for _, name := range []string{"", strings.Repeat("中", 65), "../中文", "技能/脚本", "技能\\脚本", "技能\x00", "技能\n名称", "-技能", "技能:名称", strings.Repeat("🚀", 65), "🚀|技能", "🚀<脚本>", "🚀\u202e技能", "🚀\u200b技能", "*技能"} {
		s.Name = name
		if err := bundle.Validate(s); err == nil {
			t.Errorf("unsafe name %q accepted", name)
		}
	}
}

func TestEmojiDirectoryNamesStayPortableAndDistinct(t *testing.T) {
	for _, name := range []string{"🚀中文技能", "👩🏽‍💻开发助手", "code-review", strings.Repeat("中", 64)} {
		if bundle.DirectoryName(name) != name {
			t.Errorf("ordinary name changed: %q", name)
		}
	}
	for _, name := range []string{strings.Repeat("🚀", 64), "*️⃣技能"} {
		dir := bundle.DirectoryName(name)
		if len(dir) > 200 || !bundle.ValidPath(dir) || strings.ContainsAny(dir, "<>:\"/\\|?*") {
			t.Fatalf("unsafe directory name: %q", dir)
		}
		if dir != bundle.DirectoryName(name) {
			t.Fatal("unstable directory name")
		}
		if dir == bundle.DirectoryName(name+"a") {
			t.Fatal("distinct names collided")
		}
	}
}

func TestZIPRejectsTraversalAndSymlinks(t *testing.T) {
	for _, name := range []string{"../outside", "/absolute", "folder/../../escape", "C:\\escape", "safe\\..\\escape"} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "input.zip")
			f, e := os.Create(p)
			if e != nil {
				t.Fatal(e)
			}
			z := zip.NewWriter(f)
			w, e := z.Create(name)
			if e != nil {
				t.Fatal(e)
			}
			_, _ = w.Write([]byte("unsafe"))
			if e = z.Close(); e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = bundle.ReadZIP(p); e == nil {
				t.Fatal("accepted unsafe ZIP path")
			}
		})
	}
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret")
	if e := os.WriteFile(outside, []byte("secret"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(outside, filepath.Join(dir, "secret")); e != nil {
		t.Fatal(e)
	}
	if _, e := bundle.ReadDirectory(dir); e == nil {
		t.Fatal("accepted symlink")
	}
}
func TestBundleRoundTripAndHash(t *testing.T) {
	s := demo.Skills()[0]
	b, e := bundle.ZIP(s)
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(t.TempDir(), "skill.zip")
	if e = os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	files, e := bundle.ReadZIP(p)
	if e != nil {
		t.Fatal(e)
	}
	copy := s
	copy.Files = files
	if bundle.Hash(copy) != bundle.Hash(s) {
		t.Fatal("round trip changed content")
	}
	copy.Files[0].Content += "\nchanged"
	if bundle.Hash(copy) == bundle.Hash(s) {
		t.Fatal("content change not reflected in hash")
	}
}
