package edit_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ngsanogo/yagit/internal/edit"
)

func TestAppendLineCreatesTheFile(t *testing.T) {
	t.Parallel()
	location, root := workTree(t)

	file, added, err := edit.AppendLine(location, ".gitignore", "*.log")
	if err != nil {
		t.Fatalf("AppendLine: %v", err)
	}
	if !added || file.Text != "*.log\n" {
		t.Fatalf("added = %v, text = %q; want a new file holding the line", added, file.Text)
	}
	if got := read(t, filepath.Join(root, ".gitignore")); got != "*.log\n" {
		t.Errorf("on disk: %q", got)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(root, ".gitignore"))
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		if mode := info.Mode().Perm(); mode != 0o644 {
			t.Errorf("mode = %v, want 0644 rather than the temporary file's 0600", mode)
		}
	}
}

// A last line without its newline would otherwise have the new pattern glued
// onto it, and `node_modules*.log` ignores neither of the two things asked for.
func TestAppendLineEndsTheLastLineFirst(t *testing.T) {
	t.Parallel()
	location, root := workTree(t)
	write(t, root, ".gitignore", "node_modules")

	if _, _, err := edit.AppendLine(location, ".gitignore", "*.log"); err != nil {
		t.Fatalf("AppendLine: %v", err)
	}
	if got := read(t, filepath.Join(root, ".gitignore")); got != "node_modules\n*.log\n" {
		t.Errorf("on disk: %q", got)
	}
}

func TestAppendLineKeepsWindowsEndings(t *testing.T) {
	t.Parallel()
	location, root := workTree(t)
	write(t, root, ".gitignore", "dist/\r\n")

	if _, _, err := edit.AppendLine(location, ".gitignore", "*.log"); err != nil {
		t.Fatalf("AppendLine: %v", err)
	}
	if got := read(t, filepath.Join(root, ".gitignore")); got != "dist/\r\n*.log\r\n" {
		t.Errorf("on disk: %q", got)
	}
}

func TestAppendLineLeavesALineAlreadyThere(t *testing.T) {
	t.Parallel()
	location, root := workTree(t)
	write(t, root, ".gitignore", "*.log\r\ndist/\r\n")

	_, added, err := edit.AppendLine(location, ".gitignore", "*.log")
	if err != nil {
		t.Fatalf("AppendLine: %v", err)
	}
	if added {
		t.Error("added = true for a line the file already holds")
	}
	if got := read(t, filepath.Join(root, ".gitignore")); got != "*.log\r\ndist/\r\n" {
		t.Errorf("the file changed: %q", got)
	}
}

func TestAppendLineRefusesWhatIsNotOneLine(t *testing.T) {
	t.Parallel()
	location, _ := workTree(t)

	for _, line := range []string{"", "a\nb", "a\rb", "a\x00"} {
		if _, _, err := edit.AppendLine(location, ".gitignore", line); !errors.Is(err, edit.ErrNotOneLine) {
			t.Errorf("AppendLine(%q) = %v, want ErrNotOneLine", line, err)
		}
	}
}

// A file that does not exist yet is judged by where it would be written,
// so creating one is held to the same boundary as replacing one.
func TestAppendLineCreatesNothingInTheGitDirectory(t *testing.T) {
	t.Parallel()
	location, root := workTree(t)

	_, _, err := edit.AppendLine(location, ".git/info-exclude", "*.log")
	if !errors.Is(err, edit.ErrInsideGitDir) {
		t.Fatalf("AppendLine(.git/…) = %v, want ErrInsideGitDir", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".git", "info-exclude")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file was created in the git directory: %v", err)
	}
}

func TestAppendLineCreatesNothingThroughALinkOutside(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege Windows runners do not grant")
	}
	location, root := workTree(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "elsewhere")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	_, _, err := edit.AppendLine(location, "elsewhere/.gitignore", "*.log")
	if !errors.Is(err, edit.ErrOutsideWorkTree) {
		t.Fatalf("AppendLine through a link = %v, want ErrOutsideWorkTree", err)
	}
}
