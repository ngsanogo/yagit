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

// cleanableWorkTree adds, to the tracked and modified a.txt of
// workingDirectory, one of everything `git clean` treats differently: a loose
// untracked file, an untracked folder, an empty folder the status never shows,
// an ignored file, and a nested repository.
func cleanableWorkTree(t *testing.T) (string, *git.Runner) {
	t.Helper()
	dir, runner := workingDirectory(t)

	// info/exclude rather than a .gitignore, which would itself be untracked
	// and in every list below.
	writeFile(t, dir, ".git/info/exclude", "*.log\n")

	writeFile(t, dir, "loose.txt", "throwaway\n")
	writeFile(t, dir, "build/out.js", "generated\n")
	writeFile(t, dir, "build/deep/out.map", "generated\n")
	writeFile(t, dir, "debug.log", "ignored\n")
	if err := os.MkdirAll(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatalf("mkdir empty: %v", err)
	}

	writeFile(t, dir, "nested/f.txt", "somebody else's\n")
	runGit(t, runner, filepath.Join(dir, "nested"), "init", "-b", "main")

	return dir, runner
}

func TestPreviewCleanListsWhatGitWouldRemoveAndRemovesNothing(t *testing.T) {
	t.Parallel()

	dir, runner := cleanableWorkTree(t)
	ctx := context.Background()

	preview, err := runner.PreviewClean(ctx, dir, false)
	if err != nil {
		t.Fatalf("PreviewClean: %v", err)
	}
	// Folders whole; no ignored file, no tracked file, no nested repository.
	if want := []string{"build/", "empty/", "loose.txt"}; !slices.Equal(preview.Paths, want) {
		t.Errorf("paths = %q, want %q", preview.Paths, want)
	}
	if preview.ID == "" {
		t.Error("the preview carries no fingerprint")
	}

	withIgnored, err := runner.PreviewClean(ctx, dir, true)
	if err != nil {
		t.Fatalf("PreviewClean with ignored: %v", err)
	}
	if want := []string{"build/", "debug.log", "empty/", "loose.txt"}; !slices.Equal(withIgnored.Paths, want) {
		t.Errorf("paths with ignored = %q, want %q", withIgnored.Paths, want)
	}
	if withIgnored.ID == preview.ID {
		t.Error("two different answers share a fingerprint")
	}

	for _, kept := range []string{"loose.txt", "build/out.js", "debug.log", "empty"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("the preview removed %s: %v", kept, err)
		}
	}
}

func TestCleanRemovesWhatThePreviewNamedAndNothingElse(t *testing.T) {
	t.Parallel()

	dir, runner := cleanableWorkTree(t)
	ctx := context.Background()

	preview, err := runner.PreviewClean(ctx, dir, false)
	if err != nil {
		t.Fatalf("PreviewClean: %v", err)
	}

	// Written after the list was read: nobody was shown it.
	writeFile(t, dir, "late.txt", "arrived after the preview\n")

	if err := runner.Clean(ctx, dir, preview.Paths, false); err != nil {
		t.Fatalf("Clean: %v", err)
	}

	for _, gone := range []string{"loose.txt", "build", "empty"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Errorf("%s is still there: %v", gone, err)
		}
	}
	for _, kept := range []string{"late.txt", "debug.log", "nested/f.txt"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("%s was removed and nobody was shown it: %v", kept, err)
		}
	}
	if got := readFile(t, dir, "a.txt"); got != "one\nTWO\nthree\nfour\n" {
		t.Errorf("the tracked change was touched: %q", got)
	}
}

func TestCleanWithIgnoredRemovesTheIgnoredFilesItListed(t *testing.T) {
	t.Parallel()

	dir, runner := cleanableWorkTree(t)
	ctx := context.Background()

	preview, err := runner.PreviewClean(ctx, dir, true)
	if err != nil {
		t.Fatalf("PreviewClean: %v", err)
	}
	if err := runner.Clean(ctx, dir, preview.Paths, true); err != nil {
		t.Fatalf("Clean: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "debug.log")); !os.IsNotExist(err) {
		t.Errorf("debug.log is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "nested", "f.txt")); err != nil {
		t.Errorf("the nested repository was removed: %v", err)
	}

	after, err := runner.PreviewClean(ctx, dir, true)
	if err != nil {
		t.Fatalf("PreviewClean after: %v", err)
	}
	if len(after.Paths) != 0 {
		t.Errorf("left behind: %q", after.Paths)
	}
}

// A name git quotes, and a name wildmatch would read as a pattern, both reach
// the clean as the file they are.
func TestCleanTakesNamesGitQuotesAndNamesThatLookLikePatterns(t *testing.T) {
	t.Parallel()

	dir, runner := workingDirectory(t)
	ctx := context.Background()

	writeFile(t, dir, "café.txt", "quoted by core.quotePath\n")
	writeFile(t, dir, "page/[id].tsx", "chosen\n")

	preview, err := runner.PreviewClean(ctx, dir, false)
	if err != nil {
		t.Fatalf("PreviewClean: %v", err)
	}
	if want := []string{"café.txt", "page/"}; !slices.Equal(preview.Paths, want) {
		t.Fatalf("paths = %q, want %q", preview.Paths, want)
	}

	// Only the file, so the pattern half of the test has something to miss.
	writeFile(t, dir, "page/i.tsx", "not chosen\n")
	if err := runner.Clean(ctx, dir, []string{"café.txt", "page/[id].tsx"}, false); err != nil {
		t.Fatalf("Clean: %v", err)
	}

	for _, gone := range []string{"café.txt", "page/[id].tsx"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Errorf("%s is still there: %v", gone, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "page", "i.tsx")); err != nil {
		t.Errorf("page/i.tsx was removed and nobody named it: %v", err)
	}
}

func TestCleanBatchesAlwaysCarryAPathspec(t *testing.T) {
	t.Parallel()

	if batches := git.CleanBatches(nil, false); len(batches) != 0 {
		t.Errorf("an empty list became %q", batches)
	}

	batches := git.CleanBatches([]string{"build/", "debug.log"}, true)
	want := [][]string{{"clean", "--force", "-d", "-x", "--", ":(literal)build/", ":(literal)debug.log"}}
	if !slices.EqualFunc(batches, want, slices.Equal[[]string]) {
		t.Errorf("batches = %q, want %q", batches, want)
	}

	if err := git.NewRunner(nil).Clean(context.Background(), t.TempDir(), nil, false); !errors.Is(err, git.ErrNoPaths) {
		t.Errorf("Clean with no path = %v, want ErrNoPaths", err)
	}
}
