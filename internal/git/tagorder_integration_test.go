package git_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ngsanogo/yagit/internal/git"
)

// versionCorners are tags whose order is easy to get wrong: lexicographic
// order puts v0.10.0 before v0.9.0, and git reads a digit run with a leading
// zero its own way, so v1.010 and v1.09 both sort before v1.0. They are here
// so that the tests below fail the day yagit orders tags by any rule but
// git's.
var versionCorners = []string{"v0.9.0", "v0.10.0", "v0.25.0", "v1.09", "v1.010", "v1.1", "beta"}

// taggedFile commits one file on top of the test repository and puts every
// given tag on that commit, so a single row carries them all.
func taggedFile(t *testing.T, tags ...string) (dir string, runner *git.Runner) {
	t.Helper()
	dir, runner = testRepository(t)

	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("one line\n"), 0o600); err != nil {
		t.Fatalf("write notes.txt: %v", err)
	}
	runGit(t, runner, dir, "add", "notes.txt")
	runGit(t, runner, dir, append(append([]string{}, identity...),
		"commit", "-m", "N: a file to follow")...)
	for _, name := range tags {
		runGit(t, runner, dir, "tag", name)
	}
	return dir, runner
}

// gitTagsNewestFirst asks git itself, with no yagit code in between: the
// oracle every order in these tests is held to.
func gitTagsNewestFirst(t *testing.T, runner *git.Runner, dir string, pointsAt string) []string {
	t.Helper()
	output := mustRun(t, runner, dir, "for-each-ref",
		"--sort=-version:refname", "--format=%(refname:lstrip=2)", "--points-at="+pointsAt, "refs/tags")
	return strings.Fields(string(output))
}

func tagBadges(commit git.Commit) []string {
	var names []string
	for _, decoration := range commit.Refs {
		if name, isTag := strings.CutPrefix(decoration, "tag: "); isTag {
			names = append(names, name)
		}
	}
	return names
}

// The sidebar and the badges of a row are two commands' answers about the
// same tags. They have to read in one order, and that order has to be git's.
func TestTagBadgesFollowTheSidebar(t *testing.T) {
	t.Parallel()

	dir, runner := taggedFile(t, versionCorners...)
	ctx := context.Background()

	want := gitTagsNewestFirst(t, runner, dir, "HEAD")
	if len(want) != len(versionCorners) {
		t.Fatalf("git lists %v on HEAD, expected the %d tags just made", want, len(versionCorners))
	}

	refs, err := runner.ForEachRef(ctx, dir)
	if err != nil {
		t.Fatalf("ForEachRef: %v", err)
	}
	sidebar := slices.DeleteFunc(shortNamesOfKind(refs, git.RefTag), func(name string) bool {
		return !slices.Contains(want, name)
	})
	if !slices.Equal(sidebar, want) {
		t.Errorf("sidebar = %v, want git's order %v", sidebar, want)
	}

	commits, err := runner.Log(ctx, dir)
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	if badges := tagBadges(commits[0]); !slices.Equal(badges, want) {
		t.Errorf("history badges = %v, want git's order %v", badges, want)
	}

	// A file's history is read without the refs in hand, so its badges take
	// the other road to the same order.
	history, err := runner.LogPath(ctx, dir, "HEAD", "notes.txt")
	if err != nil {
		t.Fatalf("LogPath: %v", err)
	}
	if badges := tagBadges(history[0]); !slices.Equal(badges, want) {
		t.Errorf("file history badges = %v, want git's order %v", badges, want)
	}
}

// versionsort.suffix is the repository saying that v2.0-rc1 comes before
// v2.0. The order being git's, the setting is honoured on both surfaces
// without yagit knowing it exists.
func TestTagOrderHonoursVersionsortSuffix(t *testing.T) {
	t.Parallel()

	dir, runner := taggedFile(t, "v2.0", "v2.0-rc1", "v2.0-rc2")
	ctx := context.Background()
	runGit(t, runner, dir, "config", "versionsort.suffix", "-rc")

	want := []string{"v2.0", "v2.0-rc2", "v2.0-rc1"}
	if oracle := gitTagsNewestFirst(t, runner, dir, "HEAD"); !slices.Equal(oracle, want) {
		t.Fatalf("git orders the tags %v under versionsort.suffix, this test expects %v", oracle, want)
	}

	refs, err := runner.ForEachRef(ctx, dir)
	if err != nil {
		t.Fatalf("ForEachRef: %v", err)
	}
	sidebar := slices.DeleteFunc(shortNamesOfKind(refs, git.RefTag), func(name string) bool {
		return !slices.Contains(want, name)
	})
	if !slices.Equal(sidebar, want) {
		t.Errorf("sidebar = %v, want %v", sidebar, want)
	}

	commits, err := runner.Log(ctx, dir)
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	if badges := tagBadges(commits[0]); !slices.Equal(badges, want) {
		t.Errorf("history badges = %v, want %v", badges, want)
	}

	history, err := runner.LogPath(ctx, dir, "HEAD", "notes.txt")
	if err != nil {
		t.Fatalf("LogPath: %v", err)
	}
	if badges := tagBadges(history[0]); !slices.Equal(badges, want) {
		t.Errorf("file history badges = %v, want %v", badges, want)
	}
}

// A tag and a branch of one name: for-each-ref's short form would answer
// "tags/v3" for the tag, %D says "tag: v3", and a badge looked up under the
// wrong spelling would fall out of the order.
func TestTagOrderKnowsATagThatSharesABranchName(t *testing.T) {
	t.Parallel()

	dir, runner := taggedFile(t, "v3", "v4", "v10")
	ctx := context.Background()
	runGit(t, runner, dir, "branch", "v3")

	history, err := runner.LogPath(ctx, dir, "HEAD", "notes.txt")
	if err != nil {
		t.Fatalf("LogPath: %v", err)
	}
	want := []string{"v10", "v4", "v3"}
	if badges := tagBadges(history[0]); !slices.Equal(badges, want) {
		t.Errorf("file history badges = %v, want %v", badges, want)
	}
}
