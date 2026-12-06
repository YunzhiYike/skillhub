package application

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"skillhub/contract"
	"skillhub/internal/bundle"
	"skillhub/internal/demo"
)

func TestExistingWorkspaceAddsDevinWithoutResettingConfiguration(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	open := func() *Engine {
		t.Helper()
		e, err := Open(ctx, dir, false, nil, &memoryCredentials{})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	e := open()
	custom := filepath.Join(t.TempDir(), "custom-codex")
	if _, err := e.ConfigureChannel(contract.Channel{ID: "codex", Path: custom, ProjectDir: ".custom/skills"}); err != nil {
		t.Fatal(err)
	}
	// Simulate the seven-channel release with its initialized marker already present.
	if err := e.Store.Delete(ctx, "channels", "devin"); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	e = open()
	snapshot, err := e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Channels) != 8 || len(snapshot.Skills) != 0 || len(snapshot.Projects) != 0 {
		t.Fatal("backfill reset workspace or failed to add channel")
	}
	var codex, devin contract.Channel
	if err := e.Store.Get(ctx, "channels", "codex", &codex); err != nil {
		t.Fatal(err)
	}
	if codex.Path != custom || codex.ProjectDir != ".custom/skills" {
		t.Fatal("user configuration replaced")
	}
	if err := e.Store.Get(ctx, "channels", "devin", &devin); err != nil {
		t.Fatal(err)
	}
	if devin.ProjectDir != ".devin/skills" {
		t.Fatal("missing project adapter")
	}
	devin.Path = filepath.Join(t.TempDir(), "devin-global")
	if _, err := e.ConfigureChannel(devin); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	e = open()
	defer e.Close()
	var persisted contract.Channel
	if err := e.Store.Get(ctx, "channels", "devin", &persisted); err != nil {
		t.Fatal(err)
	}
	if persisted.Path != devin.Path {
		t.Fatal("Devin user configuration replaced on restart")
	}
}

func TestDevinProjectAndGlobalInstallation(t *testing.T) {
	e, err := Open(context.Background(), t.TempDir(), false, nil, &memoryCredentials{})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	global := filepath.Join(t.TempDir(), "skills")
	if _, err := e.ConfigureChannel(contract.Channel{ID: "devin", Path: global, ProjectDir: ".devin/skills", AutoLoadMode: "file", StartupFile: filepath.Join(filepath.Dir(global), "AGENTS.md")}); err != nil {
		t.Fatal(err)
	}
	s := demo.Skills()[0]
	s.ID, s.Name, s.Channels = "", "🤖Devin技能", []string{"devin"}
	s, err = e.SaveSkill(s)
	if err != nil {
		t.Fatal(err)
	}
	var projects []string
	for i := 0; i < 2; i++ {
		p, err := e.SaveProject(contract.Project{Name: "temporary-project", Path: t.TempDir(), Channels: []string{"devin"}})
		if err != nil {
			t.Fatal(err)
		}
		projects = append(projects, p.ID)
	}
	for _, scope := range []string{"project", "global"} {
		request := contract.ApplyRequest{SkillIDs: []string{s.ID}, ProjectIDs: projects, ChannelIDs: []string{"devin"}, Scope: scope}
		plan, err := e.Plan(request)
		if err != nil {
			t.Fatal(err)
		}
		for _, target := range plan {
			if target.Status != "new" {
				t.Fatalf("Devin unsupported: %+v", target)
			}
		}
		job, err := e.QueueApply(request)
		if err != nil {
			t.Fatal(err)
		}
		if done := waitTask(t, e, job.ID); done.Status != "completed" {
			t.Fatalf("installation failed: %+v", done)
		}
		for _, target := range plan {
			if scope == "project" && filepath.Base(filepath.Dir(target.Path)) != "skills" {
				t.Fatal("wrong project directory")
			}
			if _, err := os.Stat(filepath.Join(target.Path, "SKILL.md")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(global, bundle.DirectoryName(s.Name), "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	snapshot, err := e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Installations) != 3 {
		t.Fatal("missing installation records")
	}
	for _, in := range snapshot.Installations {
		if err := e.Uninstall(in.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(in.Path); !os.IsNotExist(err) {
			t.Fatal("installation was not removed")
		}
	}
}
