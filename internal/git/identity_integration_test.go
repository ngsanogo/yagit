package git_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ngsanogo/yagit/internal/git"
)

// globalConfigIn points the global configuration at a file the test owns,
// rather than at os.DevNull from isolateGitConfiguration, so --global writes
// land somewhere they can be read back.
func globalConfigIn(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	global := filepath.Join(home, ".gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	return global
}

func TestReadAndSetIdentity(t *testing.T) {
	globalConfigIn(t)
	runner := git.NewRunner(nil)
	ctx := context.Background()

	before, err := runner.ReadIdentity(ctx)
	if err != nil {
		t.Fatalf("ReadIdentity: %v", err)
	}
	if before.Name != "" || before.Email != "" {
		t.Fatalf("expected empty identity, got %+v", before)
	}

	if err := runner.SetIdentity(ctx, "Ada Lovelace", "ada@example.com"); err != nil {
		t.Fatalf("SetIdentity: %v", err)
	}

	after, err := runner.ReadIdentity(ctx)
	if err != nil {
		t.Fatalf("ReadIdentity after set: %v", err)
	}
	if after.Name != "Ada Lovelace" || after.Email != "ada@example.com" {
		t.Fatalf("after set = %+v", after)
	}
}

// The daemon reads with no repository of its own, from whatever directory it
// was started in. A checkout there with its own user.name must not become the
// value the form shows, since the save writes the global one.
func TestReadIdentityIgnoresTheRepositoryItRunsIn(t *testing.T) {
	globalConfigIn(t)
	runner := git.NewRunner(nil)
	ctx := context.Background()

	if err := runner.SetIdentity(ctx, "Ada Lovelace", "ada@example.com"); err != nil {
		t.Fatalf("SetIdentity: %v", err)
	}
	repository := t.TempDir()
	runGit(t, runner, repository, "init", "-b", "main")
	runGit(t, runner, repository, "config", "user.name", "Somebody Local")
	t.Chdir(repository)

	read, err := runner.ReadIdentity(ctx)
	if err != nil {
		t.Fatalf("ReadIdentity: %v", err)
	}
	if read.Name != "Ada Lovelace" {
		t.Fatalf("Name = %q, want the global value, not the repository's", read.Name)
	}
}

// --global alone does not follow include.path, and an identity kept in an
// included file is an ordinary way to arrange one.
func TestReadIdentityFollowsIncludes(t *testing.T) {
	global := globalConfigIn(t)
	included := filepath.Join(filepath.Dir(global), "identity.gitconfig")
	if err := os.WriteFile(included,
		[]byte("[user]\n\tname = Ada Lovelace\n\temail = ada@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(global,
		[]byte("[include]\n\tpath = "+filepath.ToSlash(included)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	read, err := git.NewRunner(nil).ReadIdentity(context.Background())
	if err != nil {
		t.Fatalf("ReadIdentity: %v", err)
	}
	if read.Name != "Ada Lovelace" || read.Email != "ada@example.com" {
		t.Fatalf("identity = %+v, want the included values", read)
	}
}

func TestSetIdentityRefusesABlankOrMultilineValue(t *testing.T) {
	globalConfigIn(t)
	runner := git.NewRunner(nil)

	for _, input := range [][2]string{
		{" ", "ada@example.com"},
		{"Ada Lovelace", ""},
		{"Ada\nLovelace", "ada@example.com"},
	} {
		if err := runner.SetIdentity(context.Background(), input[0], input[1]); !errors.Is(err, git.ErrBadIdentity) {
			t.Errorf("SetIdentity(%q, %q) = %v, want ErrBadIdentity", input[0], input[1], err)
		}
	}
}

// A repository's own identity wins over the global one in that repository
// only, and taking it away falls back rather than leaving commits anonymous.
func TestRepositoryIdentityOverridesTheGlobalOneThere(t *testing.T) {
	globalConfigIn(t)
	runner := git.NewRunner(nil)
	ctx := context.Background()
	if err := runner.SetIdentity(ctx, "Ada Lovelace", "ada@example.com"); err != nil {
		t.Fatalf("SetIdentity: %v", err)
	}
	work, other := t.TempDir(), t.TempDir()
	runGit(t, runner, work, "init", "-b", "main")
	runGit(t, runner, other, "init", "-b", "main")

	global := git.Person{Name: "Ada Lovelace", Email: "ada@example.com"}
	if got := readIdentity(t, runner, work); got != (git.RepositoryIdentity{
		Author: global, Committer: global, Name: global.Name, Email: global.Email,
	}) {
		t.Fatalf("before = %+v, want the global identity", got)
	}

	if err := runner.SetRepositoryIdentity(ctx, work, " Ada at Work ", "ada@work.example"); err != nil {
		t.Fatalf("SetRepositoryIdentity: %v", err)
	}
	own := git.Person{Name: "Ada at Work", Email: "ada@work.example"}
	if got := readIdentity(t, runner, work); got != (git.RepositoryIdentity{
		Author: own, Committer: own, Name: own.Name, Email: own.Email, Local: true,
	}) {
		t.Errorf("after set = %+v", got)
	}
	if got := readIdentity(t, runner, other); got.Local || got.Author != global {
		t.Errorf("another repository = %+v, want it untouched", got)
	}

	for range 2 {
		if err := runner.ClearRepositoryIdentity(ctx, work); err != nil {
			t.Fatalf("ClearRepositoryIdentity: %v", err)
		}
	}
	if got := readIdentity(t, runner, work); got.Local || got.Author != global {
		t.Errorf("after clear = %+v, want the global identity back", got)
	}

	if err := runner.SetRepositoryIdentity(ctx, work, "Ada", "a\nb@example.com"); !errors.Is(err, git.ErrBadIdentity) {
		t.Errorf("a two-line email = %v, want ErrBadIdentity", err)
	}
}

// author.* and committer.* outrank user.* for their half of a commit: what
// is shown is what git records, and the override is said.
func TestRepositoryIdentityReadsWhatACommitRecords(t *testing.T) {
	globalConfigIn(t)
	runner := git.NewRunner(nil)
	work := t.TempDir()
	runGit(t, runner, work, "init", "-b", "main")
	runGit(t, runner, work, "config", "user.name", "Ada Lovelace")
	runGit(t, runner, work, "config", "user.email", "ada@example.com")
	runGit(t, runner, work, "config", "author.email", "ada@work.example")
	runGit(t, runner, work, "config", "committer.name", "Build Robot")

	got := readIdentity(t, runner, work)
	if got.Author != (git.Person{Name: "Ada Lovelace", Email: "ada@work.example"}) {
		t.Errorf("author = %+v, want author.email over user.email", got.Author)
	}
	if got.Committer != (git.Person{Name: "Build Robot", Email: "ada@example.com"}) {
		t.Errorf("committer = %+v, want committer.name over user.name", got.Committer)
	}
	if !got.Overridden || got.Guessed || got.Refused != "" {
		t.Errorf("identity = %+v, want overridden, neither guessed nor refused", got)
	}
}

// With nothing configured git either makes an identity up or, where it
// cannot or is told not to, refuses, and that refusal is what a commit would
// meet. Which of the first two happens depends on the machine's host name.
func TestRepositoryIdentitySaysWhenGitGuessesOrRefuses(t *testing.T) {
	globalConfigIn(t)
	runner := git.NewRunner(nil)
	work := t.TempDir()
	runGit(t, runner, work, "init", "-b", "main")

	got := readIdentity(t, runner, work)
	switch {
	case got.Refused != "":
		if got.Guessed || got.Author != (git.Person{}) {
			t.Errorf("refused, yet %+v", got)
		}
	case !got.Guessed || got.Author.Email == "":
		t.Errorf("identity = %+v, want a guessed one or a refusal", got)
	}

	runGit(t, runner, work, "config", "user.useConfigOnly", "true")
	got = readIdentity(t, runner, work)
	if got.Refused == "" || got.Guessed || got.Author != (git.Person{}) {
		t.Errorf("with user.useConfigOnly = %+v, want git's refusal", got)
	}
}

// The identity a global includeIf gives one repository is the one its commits
// carry, and it is not the repository's own. The condition is a branch rather
// than a directory so the test does not depend on how a platform spells its
// temporary paths.
func TestRepositoryIdentityFollowsAConditionalInclude(t *testing.T) {
	global := globalConfigIn(t)
	runner := git.NewRunner(nil)

	work := t.TempDir()
	runGit(t, runner, work, "init", "-b", "main")
	included := filepath.Join(filepath.Dir(global), "work.gitconfig")
	writeConfig := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	writeConfig(included, "[user]\n\tname = Ada at Work\n\temail = ada@work.example\n")
	writeConfig(global, "[user]\n\tname = Ada Lovelace\n\temail = ada@example.com\n"+
		"[includeIf \"onbranch:main\"]\n\tpath = "+filepath.ToSlash(included)+"\n")

	fromInclude := git.Person{Name: "Ada at Work", Email: "ada@work.example"}
	if got := readIdentity(t, runner, work); got != (git.RepositoryIdentity{
		Author: fromInclude, Committer: fromInclude, Name: fromInclude.Name, Email: fromInclude.Email,
	}) {
		t.Errorf("identity = %+v, want the included one, not local", got)
	}
}

func readIdentity(t *testing.T, runner *git.Runner, dir string) git.RepositoryIdentity {
	t.Helper()
	identity, err := runner.ReadRepositoryIdentity(context.Background(), dir)
	if err != nil {
		t.Fatalf("ReadRepositoryIdentity: %v", err)
	}
	return identity
}
