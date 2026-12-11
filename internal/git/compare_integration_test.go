package git_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ngsanogo/yagit/internal/git"
)

// Two branches that have diverged: main is ahead by one, topic ahead by two
// from the fork — so comparing HEAD=topic against refs/heads/main is
// ahead=2, behind=1.
func TestCompareAheadBehind(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)

	runGit(t, runner, dir, "init", "-b", "main")
	commitEmpty(t, runner, dir, "base")
	runGit(t, runner, dir, "branch", "topic")
	commitEmpty(t, runner, dir, "on main")
	runGit(t, runner, dir, "switch", "topic")
	commitEmpty(t, runner, dir, "topic one")
	commitEmpty(t, runner, dir, "topic two")

	result, err := runner.Compare(context.Background(), dir, "refs/heads/main")
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if result.Ahead != 2 || result.Behind != 1 {
		t.Fatalf("ahead/behind = %d/%d, want 2/1", result.Ahead, result.Behind)
	}
	if result.Head != "topic" {
		t.Errorf("Head = %q, want topic", result.Head)
	}
	if result.AgainstShort != "main" {
		t.Errorf("AgainstShort = %q, want main", result.AgainstShort)
	}
	if got := commitSubjects(result.AheadCommits); !slices.Equal(got, []string{"topic two", "topic one"}) {
		t.Errorf("AheadCommits = %q, want topic two, topic one", got)
	}
	if got := commitSubjects(result.BehindCommits); !slices.Equal(got, []string{"on main"}) {
		t.Errorf("BehindCommits = %q, want on main", got)
	}
}

func commitSubjects(commits []git.Commit) []string {
	out := make([]string, 0, len(commits))
	for _, commit := range commits {
		out = append(out, commit.Subject)
	}
	return out
}

// Each side's diff starts where the two forked: what topic changed is its
// own file and nothing of main's, even though main moved too. A tip-to-tip
// diff would show main's file as deleted on topic.
func TestDiffSinceForkLeavesTheOtherSideOut(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	ctx := context.Background()

	runGit(t, runner, dir, "init", "-b", "main")
	writeFile(t, dir, "shared.txt", "one\n")
	runGit(t, runner, dir, "add", "shared.txt")
	runGit(t, runner, dir, append(append([]string{}, identity...), "commit", "-m", "base")...)
	base := strings.TrimSpace(string(mustRun(t, runner, dir, "rev-parse", "HEAD")))
	runGit(t, runner, dir, "branch", "topic")

	writeFile(t, dir, "main.txt", "main\n")
	runGit(t, runner, dir, "add", "main.txt")
	runGit(t, runner, dir, append(append([]string{}, identity...), "commit", "-m", "on main")...)

	runGit(t, runner, dir, "switch", "topic")
	writeFile(t, dir, "topic.txt", "topic\n")
	runGit(t, runner, dir, "add", "topic.txt")
	runGit(t, runner, dir, append(append([]string{}, identity...), "commit", "-m", "on topic")...)

	result, err := runner.Compare(ctx, dir, "refs/heads/main")
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}

	theirs, err := runner.DiffSinceFork(ctx, dir, result.HeadSHA, result.AgainstSHA, git.ShowWhitespace)
	if err != nil {
		t.Fatalf("DiffSinceFork(main): %v", err)
	}
	if theirs.Base != base {
		t.Errorf("Base = %s, want the fork point %s", theirs.Base, base)
	}
	if got := paths(theirs.Files); !slices.Equal(got, []string{"main.txt"}) {
		t.Errorf("main's changes = %q, want main.txt alone", got)
	}

	ours, err := runner.DiffSinceFork(ctx, dir, result.AgainstSHA, result.HeadSHA, git.ShowWhitespace)
	if err != nil {
		t.Fatalf("DiffSinceFork(topic): %v", err)
	}
	if got := paths(ours.Files); !slices.Equal(got, []string{"topic.txt"}) {
		t.Errorf("topic's changes = %q, want topic.txt alone", got)
	}
	if !ours.Files[0].Added {
		t.Error("topic.txt is not marked as added")
	}
}

func paths(files []git.FileDiff) []string {
	out := make([]string, 0, len(files))
	for _, file := range files {
		out = append(out, file.Path)
	}
	return out
}

func mustRun(t *testing.T, runner *git.Runner, dir string, args ...string) []byte {
	t.Helper()
	output, err := runner.Run(context.Background(), dir, args...)
	if err != nil {
		t.Fatalf("git %v failed: %v", args, err)
	}
	return output
}

// Two roots share nothing to diff from. That is a fact about the history
// and is said as one, not as git's exit status.
func TestDiffSinceForkOfUnrelatedHistories(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	ctx := context.Background()

	runGit(t, runner, dir, "init", "-b", "main")
	commitEmpty(t, runner, dir, "main root")
	runGit(t, runner, dir, "switch", "--orphan", "other")
	commitEmpty(t, runner, dir, "other root")

	main := strings.TrimSpace(string(mustRun(t, runner, dir, "rev-parse", "main")))
	other := strings.TrimSpace(string(mustRun(t, runner, dir, "rev-parse", "other")))

	_, err := runner.DiffSinceFork(ctx, dir, main, other, git.ShowWhitespace)
	if !errors.Is(err, git.ErrUnrelatedHistories) {
		t.Fatalf("DiffSinceFork = %v, want ErrUnrelatedHistories", err)
	}
}

func TestDiffSinceForkRefusesAnOption(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	runGit(t, runner, dir, "init", "-b", "main")
	commitEmpty(t, runner, dir, "A")

	_, err := runner.DiffSinceFork(context.Background(), dir, "--output=x", "HEAD", git.ShowWhitespace)
	if !errors.Is(err, git.ErrBadRevision) {
		t.Fatalf("DiffSinceFork(option) = %v, want ErrBadRevision", err)
	}
}

func TestCompareRefusesShortName(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	runGit(t, runner, dir, "init", "-b", "main")
	commitEmpty(t, runner, dir, "A")

	_, err := runner.Compare(context.Background(), dir, "main")
	if !errors.Is(err, git.ErrBadRefName) {
		t.Fatalf("Compare(short) = %v, want ErrBadRefName", err)
	}
}

func TestCompareSameTip(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := git.NewRunner(nil)
	runGit(t, runner, dir, "init", "-b", "main")
	commitEmpty(t, runner, dir, "A")
	runGit(t, runner, dir, "branch", "also")

	result, err := runner.Compare(context.Background(), dir, "refs/heads/also")
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if result.Ahead != 0 || result.Behind != 0 {
		t.Fatalf("ahead/behind = %d/%d, want 0/0", result.Ahead, result.Behind)
	}
	// Empty lists, not null: the interface maps over both.
	if result.AheadCommits == nil || result.BehindCommits == nil {
		t.Errorf("lists = %v / %v, want two empty lists", result.AheadCommits, result.BehindCommits)
	}
}
