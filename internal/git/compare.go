package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// Comparing HEAD against another reference: how far each side has run,
// which commits each side holds that the other does not, and what each side
// changed since the two forked.
//
// Ahead and behind are the two halves of `rev-list --left-right --count
// HEAD...ref`. They answer the history question "how has this tip drifted
// from that one" without deciding what to do about it — merge and rebase
// each have their own plan for that, and the interface offers them from the
// counts rather than inventing a third operation.

// CompareListLimit is how many commits each side of a comparison lists.
//
// The counts stay whole; only the lists are cut. A side a hundred commits
// long is read as a summary, not row by row, and the graph is where a reader
// goes to see all of it.
const CompareListLimit = 100

// CompareResult is how HEAD stands against another reference.
type CompareResult struct {
	// Head is the branch HEAD is on, empty when detached. Display only: the
	// count always walks from the commit HEAD points at.
	Head string `json:"head"`

	// Against is the reference the client named, as CheckRefName accepted it.
	Against string `json:"against"`

	// AgainstShort is Against with the refs/{heads,remotes,tags}/ prefix
	// dropped, for a sentence that should not say "refs/heads/main".
	AgainstShort string `json:"against_short"`

	// Ahead is how many commits HEAD holds that Against does not.
	Ahead int `json:"ahead"`

	// Behind is how many commits Against holds that HEAD does not.
	Behind int `json:"behind"`

	// HeadSHA and AgainstSHA are the tips the count walked: the counts are
	// true of these two objects, whatever either name points at since.
	HeadSHA    string `json:"head_sha"`
	AgainstSHA string `json:"against_sha"`

	// AheadCommits and BehindCommits are the commits behind each count,
	// newest first, at most CompareListLimit of each. A list shorter than
	// its count is one that was cut.
	AheadCommits  []Commit `json:"ahead_commits"`
	BehindCommits []Commit `json:"behind_commits"`
}

// Compare counts how far HEAD and against have diverged.
//
// against is a full reference name (refs/heads/…, refs/remotes/…,
// refs/tags/…). Short names are refused rather than resolved through git's
// search order — the same rule LocalBranchRef exists for: a repository with
// both a branch and a tag called `release` would otherwise count against the
// tag while the interface named the branch.
//
// Unborn HEAD (no commits yet) fails at rev-parse the same way every other
// history reading does; the interface does not offer Compare until there is
// a history to compare.
func (r *Runner) Compare(ctx context.Context, dir, against string) (CompareResult, error) {
	against = strings.TrimSpace(against)
	if err := CheckRefName(against); err != nil {
		return CompareResult{}, err
	}
	// Full names only. CheckRefName accepts "main" — that is a legal ref
	// component — and git would then resolve it through its search order,
	// reaching tags before heads. The interface always sends what ForEachRef
	// listed, so a short name here is a client bug rather than a choice.
	if !strings.HasPrefix(against, "refs/") {
		return CompareResult{}, fmt.Errorf(
			"%w: %q is not a full reference name", ErrBadRefName, against)
	}

	head, err := r.ReadHEAD(ctx, dir)
	if err != nil {
		return CompareResult{}, err
	}
	if head.SHA == "" {
		return CompareResult{}, ErrNoCommits
	}

	resolved, err := r.Run(ctx, dir, "rev-parse", "--verify", against+"^{commit}")
	if err != nil {
		return CompareResult{}, err
	}
	againstSHA := strings.TrimSpace(string(resolved))

	// Both sides by object name: the counts must describe the two tips this
	// answer names, and a ref that moved between the rev-parse above and the
	// walk would otherwise be counted at a commit the answer never mentions.
	output, err := r.Run(ctx, dir, "rev-list", "--left-right", "--count",
		fmt.Sprintf("%s...%s", head.SHA, againstSHA))
	if err != nil {
		return CompareResult{}, err
	}
	ahead, behind, err := parseLeftRightCount(string(output))
	if err != nil {
		return CompareResult{}, err
	}

	aheadCommits, err := r.onlyOn(ctx, dir, head.SHA, againstSHA, ahead)
	if err != nil {
		return CompareResult{}, err
	}
	behindCommits, err := r.onlyOn(ctx, dir, againstSHA, head.SHA, behind)
	if err != nil {
		return CompareResult{}, err
	}

	headName := ""
	if !head.Detached {
		headName = head.Name
	}

	return CompareResult{
		Head:          headName,
		Against:       against,
		AgainstShort:  shortRefName(against),
		Ahead:         ahead,
		Behind:        behind,
		HeadSHA:       head.SHA,
		AgainstSHA:    againstSHA,
		AheadCommits:  aheadCommits,
		BehindCommits: behindCommits,
	}, nil
}

// onlyOn lists the commits tip reaches and other does not, newest first.
//
// count is what the left-right count already said that side holds: a side
// with none costs no walk, which is the ordinary case of a branch that is
// only behind.
func (r *Runner) onlyOn(ctx context.Context, dir, tip, other string, count int) ([]Commit, error) {
	if count == 0 {
		return []Commit{}, nil
	}
	output, err := r.Run(ctx, dir, "log", tip, "^"+other,
		"--topo-order", "--decorate=short",
		"--max-count="+strconv.Itoa(CompareListLimit),
		"--pretty=format:"+logFormat, "--")
	if err != nil {
		return nil, err
	}
	return r.parseLog(ctx, dir, output)
}

// ForkDiff is what one tip changed since it and another last shared a commit.
type ForkDiff struct {
	// Base is that shared commit: the old side of every file below, and the
	// revision an image's before side is read at.
	Base  string     `json:"base"`
	Files []FileDiff `json:"files"`
}

// DiffSinceFork reads what to changed since it and from forked: the diff from
// their merge base to to, which is what git spells `from...to`.
//
// Since the fork rather than tip against tip, because that is the question a
// comparison is asked to settle — what merging the other side would bring in.
// A tip-to-tip diff of two branches that have both moved shows every change
// on the near side as well, reversed, as if the far side had undone it.
//
// The base is read first and named in the answer, rather than left to the
// three-dot syntax, for the same reason Compare walks object names: every
// file's old side has to come from one commit the interface can also ask for
// an image at.
func (r *Runner) DiffSinceFork(
	ctx context.Context, dir, from, to string, whitespace Whitespace,
) (ForkDiff, error) {
	for _, revision := range []string{from, to} {
		if err := checkRevision(revision); err != nil {
			return ForkDiff{}, err
		}
	}

	base, err := r.mergeBase(ctx, dir, from, to)
	if err != nil {
		return ForkDiff{}, err
	}
	if base == "" {
		return ForkDiff{}, fmt.Errorf(
			"%w: %s and %s were started separately", ErrUnrelatedHistories, from, to)
	}

	args := append([]string{"diff", "--patch"}, diffArgs...)
	args = append(args, whitespace.switches()...)
	args = append(args, base, to, "--")
	patch, err := r.Exec(ctx, Command{Dir: dir, Args: args, MaxOutput: maxDiffBytes})
	if err != nil {
		return ForkDiff{}, err
	}

	files, err := ParseDiff(patch)
	if err != nil {
		return ForkDiff{}, err
	}
	if whitespace == HideWhitespace {
		counts, err := r.countChanges(ctx, dir,
			append(append([]string{"diff"}, numstatArgs...), base, to, "--"))
		if err != nil {
			return ForkDiff{}, err
		}
		files = markWhitespaceOnly(files, counts)
	}
	if files == nil {
		// Two tips can differ in history and not in content: a revert, or
		// the same change made twice. null would crash the list over it.
		files = []FileDiff{}
	}

	return ForkDiff{Base: base, Files: files}, nil
}

func shortRefName(name string) string {
	switch {
	case strings.HasPrefix(name, headsPrefix):
		return strings.TrimPrefix(name, headsPrefix)
	case strings.HasPrefix(name, remotesPrefix):
		return strings.TrimPrefix(name, remotesPrefix)
	case strings.HasPrefix(name, tagsPrefix):
		return strings.TrimPrefix(name, tagsPrefix)
	default:
		return name
	}
}
