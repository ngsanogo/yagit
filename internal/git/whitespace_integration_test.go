package git_test

import (
	"context"
	"slices"
	"testing"

	"github.com/ngsanogo/yagit/internal/git"
)

// reindented is a work tree whose a.txt has one real change and one
// reindented line, and whose b.txt was only reindented: the two shapes a
// hidden-whitespace read has to tell apart from each other and from nothing.
func reindented(t *testing.T) (string, *git.Runner) {
	t.Helper()

	dir, runner := workingDirectory(t)
	runGit(t, runner, dir, "checkout", "--", "a.txt")
	writeFile(t, dir, "b.txt", "if ok {\nrun()\n}\n")
	runGit(t, runner, dir, "add", "--", "b.txt")
	runGit(t, runner, dir, append(append([]string{}, identity...), "commit", "-m", "b")...)

	writeFile(t, dir, "a.txt", "one\n    two\nTHREE\n")
	writeFile(t, dir, "b.txt", "if ok {\n\trun()\n}\n")
	return dir, runner
}

// changedLinesOf is every added or removed line of a diff, marked + or -.
func changedLinesOf(file git.FileDiff) []string {
	var lines []string
	for _, hunk := range file.Hunks {
		for _, line := range hunk.Lines {
			switch line.Kind {
			case git.LineAdded:
				lines = append(lines, "+"+line.Text)
			case git.LineRemoved:
				lines = append(lines, "-"+line.Text)
			}
		}
	}
	return lines
}

func TestDiffWithWhitespaceHiddenShowsOnlyTheRealChange(t *testing.T) {
	t.Parallel()

	dir, runner := reindented(t)
	ctx := context.Background()

	shown, err := runner.Diff(ctx, dir, git.DiffRequest{Path: "a.txt", Side: git.DiffUnstaged})
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	hidden, err := runner.Diff(ctx, dir, git.DiffRequest{
		Path: "a.txt", Side: git.DiffUnstaged, Whitespace: git.HideWhitespace,
	})
	if err != nil {
		t.Fatalf("Diff with whitespace hidden: %v", err)
	}

	if got := changedLinesOf(shown); len(got) != 4 {
		t.Errorf("the whole diff changed %v; expected both lines out and both in", got)
	}
	if got, expected := changedLinesOf(hidden), []string{"-three", "+THREE"}; !slices.Equal(got, expected) {
		t.Errorf("with whitespace hidden the diff changed %v, expected %v", got, expected)
	}
	if hidden.WhitespaceOnly {
		t.Error("a file with a real change was called whitespace only")
	}
	// The lease of a hidden read is its own: a selection made on it is never
	// staged as if it had been made on the whole diff.
	if hidden.ID == shown.ID {
		t.Error("the hidden and the whole diff share a fingerprint")
	}
}

func TestDiffWithWhitespaceHiddenNamesAFileThatOnlyChangedWhitespace(t *testing.T) {
	t.Parallel()

	dir, runner := reindented(t)
	ctx := context.Background()

	for _, side := range []git.DiffSide{git.DiffUnstaged, git.DiffStaged} {
		if side == git.DiffStaged {
			runGit(t, runner, dir, "add", "--", "b.txt")
		}
		file, err := runner.Diff(ctx, dir, git.DiffRequest{
			Path: "b.txt", Side: side, Whitespace: git.HideWhitespace,
		})
		if err != nil {
			t.Fatalf("%s diff: %v", side, err)
		}
		if !file.WhitespaceOnly || len(file.Hunks) != 0 || file.Path != "b.txt" {
			t.Errorf("%s diff of a reindented file came back as %+v; expected no hunk and whitespace only",
				side, file)
		}
	}

	// And a file with no change at all on that side is still nothing, not
	// whitespace: b.txt is staged whole, so nothing of it is left unstaged.
	file, err := runner.Diff(ctx, dir, git.DiffRequest{
		Path: "b.txt", Side: git.DiffUnstaged, Whitespace: git.HideWhitespace,
	})
	if err != nil {
		t.Fatalf("unstaged diff: %v", err)
	}
	if file.WhitespaceOnly {
		t.Error("a file with nothing left to stage was called whitespace only")
	}
}

func TestShowWithWhitespaceHiddenStillListsEveryFile(t *testing.T) {
	t.Parallel()

	dir, runner := reindented(t)
	ctx := context.Background()

	// A rename whose content was only reindented keeps its header under
	// --ignore-all-space and loses its hunks; it is whitespace only too.
	runGit(t, runner, dir, "add", "--all")
	runGit(t, runner, dir, append(append([]string{}, identity...), "commit", "-m", "reindent")...)
	runGit(t, runner, dir, "mv", "b.txt", "c.txt")
	writeFile(t, dir, "c.txt", "if ok {\n  run()\n}\n")
	runGit(t, runner, dir, "add", "--all")
	runGit(t, runner, dir, append(append([]string{}, identity...), "commit", "-m", "move")...)

	for _, revision := range []struct {
		name     string
		expected []string
	}{
		{"HEAD~1", []string{"a.txt", "b.txt (whitespace)"}},
		{"HEAD", []string{"c.txt ← b.txt (whitespace)"}},
	} {
		detail, err := runner.Show(ctx, dir, revision.name, git.HideWhitespace)
		if err != nil {
			t.Fatalf("Show %s: %v", revision.name, err)
		}
		var got []string
		for _, file := range detail.Files {
			name := file.Path
			if file.OldPath != "" {
				name += " ← " + file.OldPath
			}
			if file.WhitespaceOnly {
				name += " (whitespace)"
			}
			got = append(got, name)
		}
		if !slices.Equal(got, revision.expected) {
			t.Errorf("Show %s with whitespace hidden listed %v, expected %v",
				revision.name, got, revision.expected)
		}
	}

	whole, err := runner.Show(ctx, dir, "HEAD~1", git.ShowWhitespace)
	if err != nil {
		t.Fatalf("Show: %v", err)
	}
	for _, file := range whole.Files {
		if file.WhitespaceOnly || len(file.Hunks) == 0 {
			t.Errorf("the whole patch has %+v; nothing is hidden there", file)
		}
	}
}

func TestShowStashWithWhitespaceHiddenStillListsEveryFile(t *testing.T) {
	t.Parallel()

	dir, runner := reindented(t)
	configureIdentity(t, runner, dir)
	pushStash(t, runner, dir, "reindent")
	sha := stashesOf(t, runner, dir)[0].SHA

	files, err := runner.ShowStash(context.Background(), dir, sha, git.HideWhitespace)
	if err != nil {
		t.Fatalf("ShowStash: %v", err)
	}
	if len(files) != 2 || files[0].WhitespaceOnly || !files[1].WhitespaceOnly {
		t.Errorf("ShowStash with whitespace hidden answered %+v; expected a.txt changed and b.txt whitespace only",
			files)
	}
}
