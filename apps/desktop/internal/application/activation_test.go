package application

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillhub/apps/desktop/internal/startup"
	"skillhub/contract"
	"skillhub/internal/demo"
)

func TestGlobalRulesInstallUpdateUninstallAndPendingRecovery(t *testing.T) {
	for _, cid := range []string{"codex", "claude", "devin"} {
		t.Run(cid, func(t *testing.T) {
			e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
			if err != nil {
				t.Fatal(err)
			}
			defer e.Close()
			base := t.TempDir()
			file := filepath.Join(base, "AGENTS.md")
			if err := os.WriteFile(file, []byte("# Existing personal rules\nKeep me.\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := e.ConfigureChannel(contract.Channel{ID: cid, Path: filepath.Join(base, "skills"), ProjectDir: ".agents/skills", AutoLoadMode: "file", StartupFile: file}); err != nil {
				t.Fatal(err)
			}
			s := demo.Skills()[0]
			s.ID, s.Channels = "", []string{cid}
			s.Files[0].Content += "\nGLOBAL_CANARY_ONE\n"
			s, err = e.SaveSkill(s)
			if err != nil {
				t.Fatal(err)
			}
			request := contract.ApplyRequest{SkillIDs: []string{s.ID}, ChannelIDs: []string{cid}, Scope: "global", Overwrite: true}
			apply := func() contract.Installation {
				t.Helper()
				job, err := e.QueueApply(request)
				if err != nil {
					t.Fatal(err)
				}
				if done := waitTask(t, e, job.ID); done.Status != "completed" {
					t.Fatalf("activation failed: %+v", done)
				}
				snapshot, err := e.Snapshot()
				if err != nil || len(snapshot.Installations) != 1 {
					t.Fatalf("missing installation: %v", err)
				}
				in := snapshot.Installations[0]
				if in.ActivationStatus != "enabled" || in.StartupHash == "" {
					t.Fatalf("startup not enabled: %+v", in)
				}
				return in
			}
			in := apply()
			firstHash := in.StartupHash
			data, _ := os.ReadFile(file)
			if !strings.Contains(string(data), "GLOBAL_CANARY_ONE") || !strings.Contains(string(data), "Keep me.") {
				t.Fatal("full Skill body or user rules missing")
			}
			s.Files[0].Content = strings.Replace(s.Files[0].Content, "GLOBAL_CANARY_ONE", "GLOBAL_CANARY_TWO", 1)
			s, err = e.SaveSkill(s)
			if err != nil {
				t.Fatal(err)
			}
			in = apply()
			data, _ = os.ReadFile(file)
			if strings.Contains(string(data), "GLOBAL_CANARY_ONE") || !strings.Contains(string(data), "GLOBAL_CANARY_TWO") {
				t.Fatal("startup retained old version")
			}
			// An updated block can also be committed while the record retains its old hash.
			in.ActivationStatus, in.StartupHash = "pending", firstHash
			if err := e.Store.Put(e.ctx, "installations", in.ID, in); err != nil {
				t.Fatal(err)
			}
			in = apply()
			// Simulate interruption after writing a rule but before saving its hash.
			in.ActivationStatus, in.StartupHash = "pending", ""
			if err := e.Store.Put(e.ctx, "installations", in.ID, in); err != nil {
				t.Fatal(err)
			}
			in = apply()
			if err := startup.Verify(file, in.StartupKey, in.StartupHash); err != nil {
				t.Fatal(err)
			}
			// A failed file uninstall must restore the startup section it just removed.
			if err := os.WriteFile(filepath.Join(in.Path, "personal.txt"), []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := e.Uninstall(in.ID); err == nil {
				t.Fatal("removed an untracked user file")
			}
			if err := startup.Verify(file, in.StartupKey, in.StartupHash); err != nil {
				t.Fatalf("startup not rolled back: %v", err)
			}
			if err := os.Remove(filepath.Join(in.Path, "personal.txt")); err != nil {
				t.Fatal(err)
			}
			if err := e.Uninstall(in.ID); err != nil {
				t.Fatal(err)
			}
			data, _ = os.ReadFile(file)
			if strings.Contains(string(data), "GLOBAL_CANARY") || !strings.Contains(string(data), "Keep me.") {
				t.Fatal("uninstall removed user rules or retained Skill")
			}
		})
	}
}

func TestEnableStartupForLegacyGlobalInstallation(t *testing.T) {
	e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	base := t.TempDir()
	c := contract.Channel{ID: "codex", Path: filepath.Join(base, "skills"), ProjectDir: ".agents/skills", AutoLoadMode: "manual"}
	if _, err := e.ConfigureChannel(c); err != nil {
		t.Fatal(err)
	}
	s := demo.Skills()[0]
	s.ID = ""
	s, err = e.SaveSkill(s)
	if err != nil {
		t.Fatal(err)
	}
	job, err := e.QueueApply(contract.ApplyRequest{SkillIDs: []string{s.ID}, ChannelIDs: []string{"codex"}, Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, job.ID); done.Status != "completed" {
		t.Fatal(done)
	}
	snapshot, err := e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	old := snapshot.Installations[0]
	old.ActivationStatus = ""
	if err := e.Store.Put(e.ctx, "installations", old.ID, old); err != nil {
		t.Fatal(err)
	}
	// Simulate an older release's record before the channel autoload profile was added.
	c.AutoLoadMode, c.StartupFile = "file", filepath.Join(base, "AGENTS.md")
	if err := e.Store.Put(e.ctx, "channels", c.ID, c); err != nil {
		t.Fatal(err)
	}
	job, err = e.EnableGlobalAutoload("codex")
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, job.ID); done.Status != "completed" {
		t.Fatal(done)
	}
	snapshot, err = e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Installations[0].ID != old.ID || snapshot.Installations[0].ActivationStatus != "enabled" {
		t.Fatal("legacy repair reinstalled files or failed to enable startup")
	}
}

func TestManualGlobalRulesAreNotReportedAsAutomaticallyLoaded(t *testing.T) {
	e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	base := t.TempDir()
	if _, err := e.ConfigureChannel(contract.Channel{ID: "cursor", Path: base, ProjectDir: ".cursor/skills", AutoLoadMode: "manual"}); err != nil {
		t.Fatal(err)
	}
	s := demo.Skills()[0]
	s.ID, s.Channels = "", []string{"cursor"}
	s, err = e.SaveSkill(s)
	if err != nil {
		t.Fatal(err)
	}
	job, err := e.QueueApply(contract.ApplyRequest{SkillIDs: []string{s.ID}, ChannelIDs: []string{"cursor"}, Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	if done := waitTask(t, e, job.ID); done.Status != "completed" {
		t.Fatalf("file installation failed: %+v", done)
	}
	snapshot, err := e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Installations[0].ActivationStatus != "manual" {
		t.Fatal("manual setup falsely reported as enabled")
	}
	text, err := e.GlobalStartupText("cursor")
	if err != nil || !strings.Contains(text, s.Files[0].Content) {
		t.Fatalf("missing manual setup content: %v", err)
	}
}
