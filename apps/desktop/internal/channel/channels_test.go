package channel

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDevinPathsAndDetection(t *testing.T) {
	home, config := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("APPDATA", config)
	global := filepath.Join(config, "devin", "skills")
	if err := os.MkdirAll(global, 0700); err != nil {
		t.Fatal(err)
	}
	for _, c := range Defaults(home) {
		if c.ID == "devin" {
			if c.Path != global || c.ProjectDir != ".devin/skills" || c.Capability != "native" || c.Status != "detected" {
				t.Fatalf("incorrect Devin adapter: %+v", c)
			}
			return
		}
	}
	t.Fatal("Devin missing")
}
