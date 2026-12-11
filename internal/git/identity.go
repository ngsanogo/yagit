package git

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// The committer identity in the user's global git configuration, and the
// pull.rebase setting beside it — read and written for the preferences
// screen. pull.rebase is shown only, because changing how pull behaves from a
// quiet preferences pane would surprise a pull button that already names
// three strategies.

// Identity is what the global configuration says about who commits, and how
// pull.rebase is set there.
type Identity struct {
	Name  string `json:"name"`
	Email string `json:"email"`

	// PullRebase is the raw value of pull.rebase when set: "true", "false",
	// "merges", "interactive", or whatever the user wrote. Empty means unset.
	PullRebase string `json:"pull_rebase"`
}

// ErrBadIdentity: a name or an email that was blank or spanned lines.
var ErrBadIdentity = errors.New("user.name and user.email must each be one non-empty line")

// globalScope is where these keys are read and written, spelled once so the
// two directions cannot disagree.
//
// Global, because the screen is about who THIS machine commits as rather than
// one repository's override — and read from the same place it writes, because
// the daemon has no repository to stand in here: a plain `git config --get`
// resolves against the daemon's working directory, which under `./do up` is a
// checkout with configuration of its own, and the form would show one value
// and save another. --includes, because --global alone stops following
// include.path, and an identity kept in an included file is common.
var globalScope = []string{"config", "--global", "--includes"}

// ReadIdentity reads user.name, user.email and pull.rebase from the global
// configuration.
//
// Unset keys are empty strings rather than errors: `git config --get` exits 1
// with an empty stderr for a key nobody set, which is the ordinary case on a
// fresh profile and what the preferences form has to show as blank.
func (r *Runner) ReadIdentity(ctx context.Context) (Identity, error) {
	name, err := r.globalValue(ctx, "user.name")
	if err != nil {
		return Identity{}, err
	}
	email, err := r.globalValue(ctx, "user.email")
	if err != nil {
		return Identity{}, err
	}
	pullRebase, err := r.globalValue(ctx, "pull.rebase")
	if err != nil {
		return Identity{}, err
	}
	return Identity{Name: name, Email: email, PullRebase: pullRebase}, nil
}

// setIdentityArgs are the two commands a save runs.
func setIdentityArgs(name, email string) [][]string {
	return [][]string{
		append(append([]string{}, globalScope[:2]...), "user.name", name),
		append(append([]string{}, globalScope[:2]...), "user.email", email),
	}
}

// SetIdentity writes user.name and user.email into the global configuration.
//
// Empty values are refused — unsetting identity is a different operation and
// not what the form offers — and so is a newline, which git would store and
// then write into the header of every commit.
func (r *Runner) SetIdentity(ctx context.Context, name, email string) error {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" || email == "" || strings.ContainsAny(name+email, "\n\r") {
		return ErrBadIdentity
	}

	for _, args := range setIdentityArgs(name, email) {
		if _, err := r.Exec(ctx, Command{Args: args}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) globalValue(ctx context.Context, key string) (string, error) {
	return r.configValue(ctx, "", globalScope, key)
}

// RepositoryIdentity is who a commit made in one repository is recorded as.
//
// The author and committer are git's own answer, from `git var`: every scope
// and include counts — an `includeIf "gitdir:…"` in the global file is how
// many people keep a work identity apart — and so do author.* and
// committer.*, which outrank user.* for their half of a commit. Where nothing
// names anyone, git makes an identity up from the account and the host name
// rather than refusing, unless user.useConfigOnly forbids it.
type RepositoryIdentity struct {
	// Author is who the next commit here will name as its author; empty when
	// git would refuse to make one.
	Author Person `json:"author"`

	// Committer is the other half of the commit, the same person unless
	// committer.* says otherwise.
	Committer Person `json:"committer"`

	// Refused is git's reason for refusing to make a commit here, as git
	// words it; empty when it would make one.
	Refused string `json:"refused,omitempty"`

	// Guessed says no configuration names the author: git made the name or
	// the address up, and the address of a laptop is rarely one anybody
	// wants published in a history.
	Guessed bool `json:"guessed"`

	// Name and Email are user.name and user.email as this repository sees
	// them, which is what giving it an identity of its own changes.
	Name  string `json:"name"`
	Email string `json:"email"`

	// Local says the repository's own configuration sets user.name or
	// user.email, over the global identity.
	Local bool `json:"local"`

	// Overridden says author.* or committer.* is set, so changing user.*
	// does not change everything a commit records.
	Overridden bool `json:"overridden"`
}

// Person is a name and an address as a commit records them.
type Person struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// identityKeys are the settings git takes a commit's people from.
const identityKeys = `^(user|author|committer)\.(name|email)$`

// ReadRepositoryIdentity reads who commits in dir are made as.
func (r *Runner) ReadRepositoryIdentity(ctx context.Context, dir string) (RepositoryIdentity, error) {
	var identity RepositoryIdentity

	settings, err := r.configMatching(ctx, dir, "--includes", identityKeys)
	if err != nil {
		return RepositoryIdentity{}, err
	}
	own, err := r.configMatching(ctx, dir, "--local", `^user\.(name|email)$`)
	if err != nil {
		return RepositoryIdentity{}, err
	}
	identity.Name = settings["user.name"]
	identity.Email = settings["user.email"]
	identity.Local = own["user.name"] != "" || own["user.email"] != ""
	for _, key := range []string{"author.name", "author.email", "committer.name", "committer.email"} {
		identity.Overridden = identity.Overridden || settings[key] != ""
	}
	identity.Guessed = (settings["user.name"] == "" && settings["author.name"] == "") ||
		(settings["user.email"] == "" && settings["author.email"] == "")

	if identity.Author, identity.Refused, err = r.person(ctx, dir, "GIT_AUTHOR_IDENT"); err != nil {
		return RepositoryIdentity{}, err
	}
	if identity.Refused != "" {
		identity.Guessed = false
		return identity, nil
	}
	if identity.Committer, identity.Refused, err = r.person(ctx, dir, "GIT_COMMITTER_IDENT"); err != nil {
		return RepositoryIdentity{}, err
	}
	return identity, nil
}

// person asks git who it would record for one half of a commit. git var is
// strict the way git commit is, so a refusal there is the refusal a commit
// would meet, and its reason is returned rather than an error.
func (r *Runner) person(ctx context.Context, dir, variable string) (Person, string, error) {
	output, err := r.Exec(ctx, Command{Dir: dir, Args: []string{"var", variable}})
	var failure *Error
	if errors.As(err, &failure) && failure.ExitCode == 128 && strings.Contains(failure.Stderr, "fatal: ") {
		reason := failure.Stderr[strings.LastIndex(failure.Stderr, "fatal: ")+len("fatal: "):]
		return Person{}, strings.TrimSpace(reason), nil
	}
	if err != nil {
		return Person{}, "", err
	}
	// "Name <email> 1700000000 +0100": the name runs to the last " <", the
	// address to the ">" after it, and the time follows.
	line := strings.TrimSpace(string(output))
	open := strings.LastIndex(line, " <")
	closing := strings.LastIndex(line, ">")
	if open < 0 || closing < open {
		return Person{}, "", fmt.Errorf("git var %s answered %q, which names nobody", variable, line)
	}
	return Person{Name: line[:open], Email: line[open+2 : closing]}, "", nil
}

// configMatching reads every setting whose key matches pattern, the last
// value of each winning as it does for git, and none as an empty map rather
// than as git's exit code 1.
func (r *Runner) configMatching(ctx context.Context, dir, scope, pattern string) (map[string]string, error) {
	output, err := r.Exec(ctx, Command{Dir: dir, Args: []string{"config", scope, "--null", "--get-regexp", pattern}})
	settings := map[string]string{}
	if err != nil {
		var failure *Error
		if errors.As(err, &failure) && failure.ExitCode == 1 && strings.TrimSpace(failure.Stderr) == "" {
			return settings, nil
		}
		return nil, fmt.Errorf("reading the identity settings: %w", err)
	}
	// With --null each entry is the key, a newline, the value and a NUL.
	for entry := range strings.SplitSeq(string(output), "\x00") {
		key, value, _ := strings.Cut(entry, "\n")
		if key != "" {
			settings[strings.ToLower(key)] = strings.TrimSpace(value)
		}
	}
	return settings, nil
}

// SetRepositoryIdentity gives one repository an identity of its own, in its
// own configuration: every other repository keeps the global one.
func (r *Runner) SetRepositoryIdentity(ctx context.Context, dir, name, email string) error {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" || email == "" || strings.ContainsAny(name+email, "\n\r") {
		return ErrBadIdentity
	}
	for _, args := range [][]string{
		{"config", "--local", "user.name", name},
		{"config", "--local", "user.email", email},
	} {
		if _, err := r.Exec(ctx, Command{Dir: dir, Args: args}); err != nil {
			return err
		}
	}
	return nil
}

// ClearRepositoryIdentity takes the repository's own identity away, so its
// commits fall back to the global one. Clearing one that is not there is not
// an error: the state asked for is the state reached.
func (r *Runner) ClearRepositoryIdentity(ctx context.Context, dir string) error {
	for _, key := range []string{"user.name", "user.email"} {
		_, err := r.Exec(ctx, Command{Dir: dir, Args: []string{"config", "--local", "--unset-all", key}})
		var failure *Error
		// 5 is git config's "you tried to unset an option which does not
		// exist".
		if errors.As(err, &failure) && failure.ExitCode == 5 {
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// configValue reads one key in dir with the given scope arguments, and an
// unset key as empty rather than as git's exit code 1.
func (r *Runner) configValue(ctx context.Context, dir string, scope []string, key string) (string, error) {
	args := append(append([]string{}, scope...), "--get", key)
	output, err := r.Exec(ctx, Command{Dir: dir, Args: args})
	if err != nil {
		var failure *Error
		if errors.As(err, &failure) && failure.ExitCode == 1 && strings.TrimSpace(failure.Stderr) == "" {
			return "", nil
		}
		return "", fmt.Errorf("reading %s: %w", key, err)
	}
	return strings.TrimSpace(string(output)), nil
}
