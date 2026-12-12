package git

import (
	"context"
	"fmt"
	"strings"
)

// Cleaning: removing what git does not track, in bulk, after asking git what
// that is.
//
// DiscardUntracked in staging.go removes files the interface named one at a
// time from the status. This is the other shape, and git is the one listing:
// `git clean --dry-run` names folders whole, empty ones included, which the
// status never shows, and ignored files on request. The removal is then
// pointed at exactly that list rather than at the work tree, so nothing that
// appeared after the list was read goes with it.

// CleanPreview is what `git clean --dry-run` says it would remove.
type CleanPreview struct {
	// Paths are relative to the top of the work tree, in git's order. A
	// folder ends in "/" and goes with everything in it that git would
	// remove.
	Paths []string `json:"paths"`

	// ID fingerprints git's answer. The clean itself reads the dry run again
	// and refuses when the two differ: what is removed is what was shown, or
	// nothing is.
	ID string `json:"id"`
}

// CleanDryRunArgs is the listing PreviewClean runs.
//
// -d because a folder git has never seen is one entry to the user and a
// hundred to the status, and because an empty folder is invisible to the
// status altogether. -x only when asked: ignored files are build output and
// local configuration, and an `.env` removed by a button that did not say so
// is a credential somebody has to go and find again.
func CleanDryRunArgs(ignored bool) []string {
	args := []string{"clean", "--dry-run", "-d"}
	if ignored {
		args = append(args, "-x")
	}
	return args
}

// PreviewClean asks git what a clean would remove, and removes nothing.
//
// A nested repository is not in the answer: without a second --force,
// `git clean -d` leaves a folder holding its own `.git` alone, and this never
// passes one. Somebody else's history is not untracked clutter.
func (r *Runner) PreviewClean(ctx context.Context, dir string, ignored bool) (CleanPreview, error) {
	output, err := r.Exec(ctx, Command{
		Dir:       dir,
		Args:      CleanDryRunArgs(ignored),
		MaxOutput: maxDiffBytes,
	})
	if err != nil {
		return CleanPreview{}, err
	}

	paths, err := ParseCleanPreview(output)
	if err != nil {
		return CleanPreview{}, err
	}
	return CleanPreview{Paths: paths, ID: Fingerprint(output)}, nil
}

// cleanWouldRemove and cleanWouldSkip are git's two sentences, in English
// because commandEnvironment forces LC_ALL=C.
const (
	cleanWouldRemove = "Would remove "
	cleanWouldSkip   = "Would skip repository "
)

// ParseCleanPreview reads the paths out of `git clean --dry-run`.
//
// One path per line, C-quoted whenever git could not write it plainly — a
// newline in a name arrives as `\n` between quotes, so splitting on newlines
// cannot cut one name in two. Lines are not trimmed: a name may end in a
// space, and that space is part of what gets removed.
//
// A line this does not recognise is refused rather than skipped. Skipping it
// would leave a path out of the list the user approves; refusing leaves the
// work tree alone and says what git answered.
func ParseCleanPreview(output []byte) ([]string, error) {
	// make, not nil: the list leaves as JSON, and null is not an empty list.
	paths := make([]string, 0)
	for line := range strings.SplitSeq(strings.TrimSuffix(string(output), "\n"), "\n") {
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, cleanWouldSkip):
			continue
		case strings.HasPrefix(line, cleanWouldRemove):
			name, err := unquotePath(strings.TrimPrefix(line, cleanWouldRemove))
			if err != nil {
				return nil, err
			}
			if name == "" {
				return nil, fmt.Errorf("git clean --dry-run named an empty path: %q", line)
			}
			paths = append(paths, name)
		default:
			return nil, fmt.Errorf("git clean --dry-run answered a line yagit cannot read: %q", line)
		}
	}
	return paths, nil
}

// CleanBatches is the command, or commands, Clean runs over paths. See
// DiscardTrackedArgs for why it is exported.
//
// Every path goes as a `:(literal)` pathspec, so the command only ever reaches
// what the preview named. It is never run without one: `git clean --force -d`
// with no pathspec removes everything untracked in the work tree, including
// whatever was written after the user read the list.
func CleanBatches(paths []string, ignored bool) [][]string {
	head := []string{"clean", "--force", "-d"}
	if ignored {
		head = append(head, "-x")
	}
	return cleanBatches(append(head, "--"), paths)
}

// Clean removes the paths a preview named, and only those.
//
// Destructive, and unrecoverable: nothing it removes was ever committed. The
// interface shows the list and these commands before calling it.
func (r *Runner) Clean(ctx context.Context, dir string, paths []string, ignored bool) error {
	if len(paths) == 0 {
		return ErrNoPaths
	}
	for _, args := range CleanBatches(paths, ignored) {
		if _, err := r.Exec(ctx, Command{Dir: dir, Args: args, Timeout: rewriteTimeout}); err != nil {
			return err
		}
	}
	return nil
}
