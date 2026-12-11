package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// ignoresItself answers for one name without git, so git checks it: each
// line is put to git's own matcher against a .gitignore in a scratch
// repository. Case is ignored on both sides, as ignoresItself always ignores
// it. A line marked wider is one ignoresItself refuses on purpose although
// git would not match it; every other answer must be git's.
func TestIgnoresItselfAgreesWithGit(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runner := NewRunner(nil)
	ctx := context.Background()
	if _, err := runner.Exec(ctx, Command{Dir: dir, Args: []string{"init", "--quiet"}}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	lines := []struct {
		pattern string
		wider   bool
	}{
		{pattern: "*"}, {pattern: "**"}, {pattern: ".*"}, {pattern: "*.*"},
		{pattern: ".git*"}, {pattern: ".gitignore"}, {pattern: "/.gitignore"},
		{pattern: "**/.gitignore"}, {pattern: "/**/.gitignore"}, {pattern: "**/**/*"},
		{pattern: ".GITIGNORE"}, {pattern: "*IGNORE"}, {pattern: "[.]gitignore"},
		{pattern: "[!x]gitignore"}, {pattern: "[^x]gitignore"}, {pattern: `\.gitignore`},
		{pattern: ".gitignor?"}, {pattern: "?gitignore"}, {pattern: ".gitignore*"},
		{pattern: "[[:punct:]]gitignore"},
		{pattern: "[[:digit:]]gitignore", wider: true},

		{pattern: "*.log"}, {pattern: "build/"}, {pattern: ".gitignore/"},
		{pattern: "/.gitignore/"}, {pattern: "*/"}, {pattern: "*/.gitignore"},
		{pattern: "sub/.gitignore"}, {pattern: ".gitignore/**"}, {pattern: ".gitignore.bak"},
		{pattern: ".git"}, {pattern: "[x]gitignore"}, {pattern: "[!.]gitignore"},
		{pattern: "["}, {pattern: "gitignore"},
	}
	for _, line := range lines {
		output, err := runner.Exec(ctx, Command{Dir: dir, Args: []string{
			"-c", "core.ignoreCase=true",
			"ls-files", "--others", "--ignored", "--exclude=" + line.pattern, "--", ".gitignore",
		}})
		if err != nil {
			t.Fatalf("%q: %v", line.pattern, err)
		}
		byGit := len(output) > 0
		want := byGit || line.wider
		if got := ignoresItself(line.pattern); got != want {
			t.Errorf("ignoresItself(%q) = %v; git matches it: %v", line.pattern, got, byGit)
		}
		if line.wider && byGit {
			t.Errorf("%q is marked wider but git matches it too", line.pattern)
		}
	}
}
