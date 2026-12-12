package git_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ngsanogo/yagit/internal/git"
)

func TestLocalExecutableSettingsAgainstARealRepository(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	runGit(t, runner, dir, "init", "-b", "main")

	settings, err := runner.LocalExecutableSettings(context.Background(), dir)
	if err != nil {
		t.Fatalf("LocalExecutableSettings: %v", err)
	}
	if len(settings) != 0 {
		t.Fatalf("a fresh repository names nothing, got %+v", settings)
	}

	// Boolean values pick git's own daemon or none, and run nothing of the
	// repository's.
	runGit(t, runner, dir, "config", "core.fsmonitor", "false")
	settings, err = runner.LocalExecutableSettings(context.Background(), dir)
	if err != nil {
		t.Fatalf("LocalExecutableSettings: %v", err)
	}
	if len(settings) != 0 {
		t.Fatalf("core.fsmonitor=false is not a program, got %+v", settings)
	}

	runGit(t, runner, dir, "config", "core.fsmonitor", "/opt/example/fsmonitor-hook")

	// One step removed: an include the repository's config points at.
	included := filepath.Join(dir, ".git", "extra.config")
	if err := os.WriteFile(included, []byte("[gpg]\n\tprogram = /opt/example/sign\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, runner, dir, "config", "include.path", "extra.config")

	settings, err = runner.LocalExecutableSettings(context.Background(), dir)
	if err != nil {
		t.Fatalf("LocalExecutableSettings: %v", err)
	}
	want := []git.ExecutableSetting{
		{Key: "core.fsmonitor", Value: "/opt/example/fsmonitor-hook"},
		{Key: "gpg.program", Value: "/opt/example/sign"},
	}
	if len(settings) != len(want) {
		t.Fatalf("settings = %+v, want %+v", settings, want)
	}
	for i := range want {
		if settings[i] != want[i] {
			t.Errorf("settings[%d] = %+v, want %+v", i, settings[i], want[i])
		}
	}
}
