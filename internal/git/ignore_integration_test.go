package git_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ngsanogo/yagit/internal/git"
)

// git's own matcher decides, and each case below is a way a hand-written one
// gets it wrong: an anchored name, a pattern at any depth, a directory, and a
// file some rule already hides.
func TestPreviewIgnoreNamesWhatWouldLeaveTheList(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	runGit(t, runner, dir, "init", "-b", "main")
	writeFile(t, dir, ".gitignore", "*.tmp\n")
	writeFile(t, dir, "a.log", "")
	writeFile(t, dir, "sub/a.log", "")
	writeFile(t, dir, "sub/notes.txt", "")
	writeFile(t, dir, "scratch.tmp", "")

	cases := []struct {
		pattern string
		want    []string
	}{
		{"*.log", []string{"a.log", "sub/a.log"}},
		{"/a.log", []string{"a.log"}},
		{"a.log", []string{"a.log", "sub/a.log"}},
		{"/sub/", []string{"sub/a.log", "sub/notes.txt"}},
		{"scratch.tmp", []string{}},
	}
	for _, c := range cases {
		preview, err := runner.PreviewIgnore(context.Background(), dir, c.pattern)
		if err != nil {
			t.Fatalf("PreviewIgnore(%q): %v", c.pattern, err)
		}
		if !slices.Equal(preview.Hidden, c.want) || preview.Count != len(c.want) {
			t.Errorf("PreviewIgnore(%q) = %q (%d), want %q", c.pattern, preview.Hidden, preview.Count, c.want)
		}
	}
}

func TestPreviewIgnoreRefusesWhatIsNotAPattern(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	runGit(t, runner, dir, "init", "-b", "main")

	for _, pattern := range []string{
		"", "  ", "# note", "a\nb", "trailing ", "!keep.log",
		// Each would hide the .gitignore it is written to, which does not
		// exist in this repository yet: the answer comes from the line.
		"*", ".*", ".gitignore", "/.gitignore", ".git*", "**/.gitignore",
	} {
		_, err := runner.PreviewIgnore(context.Background(), dir, pattern)
		if !errors.Is(err, git.ErrBadIgnorePattern) {
			t.Errorf("PreviewIgnore(%q) = %v, want ErrBadIgnorePattern", pattern, err)
		}
	}
	if err := git.CheckIgnorePattern(`trailing\ `); err != nil {
		t.Errorf("an escaped trailing space is a pattern: %v", err)
	}
	for _, pattern := range []string{"*.log", "/.gitignore/", `\!important`, ".gitignore.bak"} {
		if err := git.CheckIgnorePattern(pattern); err != nil {
			t.Errorf("CheckIgnorePattern(%q) = %v, want it accepted", pattern, err)
		}
	}
}

// A line in .gitignore does nothing to a file git already tracks, so the
// preview names those apart — a file inside a matched folder included, which
// is the case `git rm --cached` alone, without -r, would otherwise miss.
func TestPreviewIgnoreNamesTrackedFilesApart(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	runGit(t, runner, dir, "init", "-b", "main")
	writeFile(t, dir, "build/app.o", "binary")
	writeFile(t, dir, "build/deep/lib.o", "binary")
	writeFile(t, dir, "src/main.c", "int main;")
	runGit(t, runner, dir, "add", "-A")
	runGit(t, runner, dir, "-c", "user.name=Example", "-c", "user.email=dev@example.org",
		"commit", "-m", "first")
	writeFile(t, dir, "build/new.o", "binary")

	preview, err := runner.PreviewIgnore(context.Background(), dir, "/build/")
	if err != nil {
		t.Fatalf("PreviewIgnore: %v", err)
	}
	if !slices.Equal(preview.Hidden, []string{"build/new.o"}) {
		t.Errorf("Hidden = %q, want the one untracked file", preview.Hidden)
	}
	if want := []string{"build/app.o", "build/deep/lib.o"}; !slices.Equal(preview.Tracked, want) ||
		preview.TrackedCount != 2 {
		t.Errorf("Tracked = %q (%d), want %q", preview.Tracked, preview.TrackedCount, want)
	}

	if err := runner.Untrack(context.Background(), dir, preview.Tracked); err != nil {
		t.Fatalf("Untrack: %v", err)
	}
	after, err := runner.TrackedMatching(context.Background(), dir, "/build/")
	if err != nil {
		t.Fatalf("TrackedMatching: %v", err)
	}
	if len(after) != 0 {
		t.Errorf("still tracked after Untrack: %q", after)
	}
	if _, err := os.Stat(filepath.Join(dir, "build", "deep", "lib.o")); err != nil {
		t.Errorf("Untrack removed the file from disk: %v", err)
	}
}
