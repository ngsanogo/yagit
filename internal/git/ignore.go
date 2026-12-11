package git

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Ignoring files: which ones a new .gitignore line would hide, which tracked
// ones it would name and leave listed, and taking those out of the index.
//
// The line itself is written by package edit, which owns the work tree's
// files; what git answers is the effect. A pattern is easy to get subtly
// wrong — `build` matches a file of that name at any depth, `/build` only at
// the top — and the list of files it would hide is how a reader checks one
// before it is written.

// ErrBadIgnorePattern: the line is not one a .gitignore can use as a pattern.
var ErrBadIgnorePattern = errors.New("not a usable ignore pattern")

// IgnoreHiddenLimit caps the paths a plan names. The count stays whole.
const IgnoreHiddenLimit = 200

// CheckIgnorePattern refuses a line that would not act as a pattern.
//
// Several lines would be several patterns where one was shown. A blank line
// and a `#` comment match nothing, and a line ending in an unescaped space
// loses it, so what was shown would not be what git reads.
func CheckIgnorePattern(pattern string) error {
	switch {
	case strings.TrimSpace(pattern) == "":
		return fmt.Errorf("%w: it is empty", ErrBadIgnorePattern)
	case strings.ContainsAny(pattern, "\r\n\x00"):
		return fmt.Errorf("%w: %q is more than one line", ErrBadIgnorePattern, pattern)
	case strings.HasPrefix(pattern, "#"):
		return fmt.Errorf("%w: %q is a comment, which matches nothing", ErrBadIgnorePattern, pattern)
	case strings.HasPrefix(pattern, "!"):
		// A negation brings back what an earlier line hid: the opposite of
		// what this action is for, and of what its preview can show, since
		// a file that reappears was never in the list it reads.
		return fmt.Errorf("%w: %q starts with !, which brings files back rather than hiding them",
			ErrBadIgnorePattern, pattern)
	case ignoresItself(pattern):
		// The line lives in that file. Hidden by its own rule, the file
		// leaves the changes list and cannot be committed, and a tracked one
		// would be offered for untracking with the files it names. Asked of
		// the pattern rather than of the work tree, because the file may not
		// exist until this line creates it.
		return fmt.Errorf("%w: %q would also ignore .gitignore, the file that holds it",
			ErrBadIgnorePattern, pattern)
	case strings.HasSuffix(pattern, " ") && !strings.HasSuffix(pattern, `\ `):
		return fmt.Errorf("%w: %q ends in a space git drops", ErrBadIgnorePattern, pattern)
	}
	return nil
}

// IgnorePreview is what adding a pattern to .gitignore would change.
type IgnorePreview struct {
	// Hidden are the untracked files listed now that the pattern would hide,
	// at most IgnoreHiddenLimit of them; Count is how many there are.
	Hidden []string `json:"hidden"`
	Count  int      `json:"count"`

	// Tracked are the files git already tracks that the pattern matches, at
	// most IgnoreHiddenLimit of them. The line does nothing to these: git
	// keeps listing a tracked file whatever .gitignore says, until it is
	// taken out of the index.
	Tracked      []string `json:"tracked"`
	TrackedCount int      `json:"tracked_count"`

	// AllTracked is every tracked match, for the command that would take
	// them out of the index: past the limit it still has to name them all.
	AllTracked []string `json:"-"`
}

// PreviewIgnore lists the untracked files pattern would hide.
//
// Two listings of the untracked files git does not already ignore, one with
// the pattern added: the difference is exactly what would leave the changes
// list. git's own matcher answers, so nothing here re-implements wildmatch,
// and the pattern is read from the top of the work tree, where it is written.
// One difference is git's own: a pattern on the command line outranks every
// .gitignore, so a `!` line in a deeper one that would bring a file back is
// not weighed here. The list can then name a file that stays — never miss one
// that goes.
func (r *Runner) PreviewIgnore(ctx context.Context, dir, pattern string) (IgnorePreview, error) {
	if err := CheckIgnorePattern(pattern); err != nil {
		return IgnorePreview{}, err
	}

	listing := []string{"ls-files", "-z", "--others", "--exclude-standard"}
	before, err := r.Exec(ctx, Command{Dir: dir, Args: listing, MaxOutput: maxDiffBytes})
	if err != nil {
		return IgnorePreview{}, err
	}
	after, err := r.Exec(ctx, Command{
		Dir:       dir,
		Args:      append(append([]string{}, listing...), "--exclude="+pattern),
		MaxOutput: maxDiffBytes,
	})
	if err != nil {
		return IgnorePreview{}, err
	}

	still := map[string]bool{}
	for path := range strings.SplitSeq(string(after), "\x00") {
		still[path] = true
	}
	var hidden []string
	for path := range strings.SplitSeq(string(before), "\x00") {
		if path != "" && !still[path] {
			hidden = append(hidden, path)
		}
	}

	tracked, err := r.TrackedMatching(ctx, dir, pattern)
	if err != nil {
		return IgnorePreview{}, err
	}

	preview := IgnorePreview{Count: len(hidden), TrackedCount: len(tracked), AllTracked: tracked}
	preview.Hidden = firstOf(hidden, IgnoreHiddenLimit)
	preview.Tracked = firstOf(tracked, IgnoreHiddenLimit)
	return preview, nil
}

// TrackedMatching lists the tracked files pattern matches, a file inside a
// matched folder included: the files a .gitignore line names and cannot hide.
func (r *Runner) TrackedMatching(ctx context.Context, dir, pattern string) ([]string, error) {
	if err := CheckIgnorePattern(pattern); err != nil {
		return nil, err
	}
	output, err := r.Exec(ctx, Command{
		Dir:       dir,
		Args:      []string{"ls-files", "-z", "--cached", "--ignored", "--exclude=" + pattern},
		MaxOutput: maxDiffBytes,
	})
	if err != nil {
		return nil, err
	}

	// An unmerged path is in the index once per stage, and ls-files names it
	// once per entry.
	seen := map[string]bool{}
	var paths []string
	for path := range strings.SplitSeq(string(output), "\x00") {
		if path != "" && !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	return paths, nil
}

// UntrackArgs is `git rm --cached` over paths: they leave the index and stay
// on disk. See DiscardTrackedArgs for why the line is built in one place.
func UntrackArgs(paths []string) []string {
	tail, _ := pathspecs(paths)
	return append([]string{"rm", "--cached", "--quiet"}, tail...)
}

// Untrack takes paths out of the index and leaves the files where they are.
//
// The next commit records them as deleted. Nothing on this disk changes, but
// git deletes them from the work tree of anyone who later checks that commit
// out over one that had them, which is why the interface says so first.
func (r *Runner) Untrack(ctx context.Context, dir string, paths []string) error {
	if len(paths) == 0 {
		return ErrNoPaths
	}
	_, stdin := pathspecs(paths)
	_, err := r.Exec(ctx, Command{Dir: dir, Args: UntrackArgs(paths), Stdin: stdin})
	return err
}

// firstOf is at most limit of paths, and never nil: the lists leave as JSON,
// and an absent list and an empty one are two answers.
func firstOf(paths []string, limit int) []string {
	if len(paths) > limit {
		paths = paths[:limit]
	}
	return append([]string{}, paths...)
}

// ignoresItself reports whether a line would match the top-level .gitignore
// it is appended to.
//
// One fixed name answers it, so this is far less than a matcher: a pattern
// ending in a slash names only folders; a leading slash and leading "**/"
// match at the top; any other slash needs a folder the name is not in; what
// is left is a glob on the name. It leans towards yes where git's rules are
// wider than path.Match. Case is ignored, as git ignores it on the
// case-insensitive file systems where core.ignoreCase is on by default, and a
// POSIX class such as [[:digit:]] counts as any one character. Refusing an
// unusual line wrongly costs a retype; letting through one that hides the
// file costs a .gitignore nobody can commit.
func ignoresItself(pattern string) bool {
	if strings.HasSuffix(pattern, "/") {
		return false
	}
	glob := strings.TrimPrefix(pattern, "/")
	for strings.HasPrefix(glob, "**/") {
		glob = strings.TrimPrefix(glob, "**/")
	}
	if strings.Contains(glob, "/") {
		return false
	}
	glob = posixClass.ReplaceAllString(glob, "?")
	glob = strings.ReplaceAll(glob, "[!", "[^")
	matched, err := path.Match(strings.ToLower(glob), ".gitignore")
	// A malformed bracket is one git matches nothing with either.
	return err == nil && matched
}

// posixClass is a bracket expression holding a POSIX class, which
// path.Match does not know.
var posixClass = regexp.MustCompile(`\[[^\]]*\[:[a-z]+:\][^\]]*\]`)
