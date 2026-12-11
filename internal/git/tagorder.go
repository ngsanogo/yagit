package git

import (
	"context"
	"slices"
	"strings"
)

// One order for tags on every surface, and it is git's.
//
// The sidebar lists the tags for-each-ref answered; the badges on a history
// row come from %D. Left alone the two disagree: a row carrying v0.9.0,
// v0.10.0 and v0.25.0 prints them in an order of its own, and the same three
// tags read differently an inch apart.
//
// yagit holds no version comparison to settle it. git sorts, under
// --sort=version:refname, and everything in this file only keeps the order git
// answered. A comparison written here would be a second opinion on the corners
// git settles its own way — a digit run with a leading zero, a repository's
// versionsort.suffix — and a second opinion is two orders on one screen the
// day it differs.

// tagDecorationPrefix is how %D spells a tag, and the only decoration that
// carries a prefix at all.
const tagDecorationPrefix = "tag: "

// tagRefPrefix is the namespace git keeps tags under.
const tagRefPrefix = "refs/tags/"

// withTagsNewestFirst leaves everything that is not a tag in the order git
// printed it and sends the tags to the end, newest first.
//
// The refs arrive from for-each-ref --sort=version:refname, oldest version
// first, so newest first is that same run read backwards. Asking git for
// `--sort=-version:refname` instead would turn the branches around with them.
func withTagsNewestFirst(refs []Ref) []Ref {
	ordered := make([]Ref, 0, len(refs))
	tags := make([]Ref, 0, len(refs))
	for _, ref := range refs {
		if ref.Kind == RefTag {
			tags = append(tags, ref)
			continue
		}
		ordered = append(ordered, ref)
	}

	slices.Reverse(tags)
	return append(ordered, tags...)
}

// tagDecorationsLast keeps HEAD, the branches and the remotes in the order %D
// printed them and sends the tag decorations to the end, in the order they
// came.
//
// The tags move past the remotes on the way, which is where the sidebar lists
// them. Which tag comes first among several is not decided here: that takes
// git's version order, and a tagOrder carries it.
func tagDecorationsLast(decorations []string) []string {
	ordered := make([]string, 0, len(decorations))
	tags := make([]string, 0, len(decorations))
	for _, decoration := range decorations {
		if isTagDecoration(decoration) {
			tags = append(tags, decoration)
			continue
		}
		ordered = append(ordered, decoration)
	}
	return append(ordered, tags...)
}

func isTagDecoration(decoration string) bool {
	return strings.HasPrefix(decoration, tagDecorationPrefix)
}

// tagOrder is the place each tag holds in the sidebar, by short name: 0 for
// the one at the top.
type tagOrder map[string]int

// tagOrderOf reads the order out of a ref list that already carries it — the
// one ForEachRef answered, tags newest first.
//
// A caller that holds the refs orders its badges from the very list the
// sidebar draws, and no second command can disagree with the first.
func tagOrderOf(refs []Ref) tagOrder {
	order := tagOrder{}
	for _, ref := range refs {
		if ref.Kind == RefTag {
			order[ref.ShortName] = len(order)
		}
	}
	return order
}

// apply puts the tag badges of every commit in the sidebar's order.
//
// A tag the order does not know — created between the two reads — goes after
// the ones it does, where git printed it: the sort is stable, so a commit's
// badges never change places from one refresh to the next for no reason.
func (order tagOrder) apply(commits []Commit) {
	for index := range commits {
		tags := tagDecorationsOf(commits[index].Refs)
		if len(tags) < 2 {
			continue
		}
		slices.SortStableFunc(tags, func(a, b string) int {
			return order.place(a) - order.place(b)
		})
	}
}

func (order tagOrder) place(decoration string) int {
	if place, known := order[strings.TrimPrefix(decoration, tagDecorationPrefix)]; known {
		return place
	}
	return len(order)
}

// tagDecorationsOf answers the tags at the end of a commit's decorations,
// which is where parseRefDecoration put them. It shares the slice's storage:
// sorting the answer reorders the commit's own badges.
func tagDecorationsOf(decorations []string) []string {
	first := slices.IndexFunc(decorations, isTagDecoration)
	if first < 0 {
		return nil
	}
	return decorations[first:]
}

// parseLog is ParseLog for a caller that does not hold the refs: the commits,
// their tag badges in the sidebar's order.
//
// git is asked for that order only when one commit carries two tags or more.
// A single badge has no order to get wrong, and that is nearly every list
// this is called on.
func (r *Runner) parseLog(ctx context.Context, dir string, output []byte) ([]Commit, error) {
	commits, err := ParseLog(output)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(commits, carriesSeveralTags) {
		return commits, nil
	}

	order, err := r.tagOrder(ctx, dir)
	if err != nil {
		return nil, err
	}
	order.apply(commits)
	return commits, nil
}

func carriesSeveralTags(commit Commit) bool {
	return len(tagDecorationsOf(commit.Refs)) > 1
}

// tagOrder asks git for the tags, newest version first — the order ForEachRef
// gives the sidebar.
//
// lstrip=2 rather than refname:short: the short form grows a "tags/" in front
// of a tag that shares its name with a branch, and %D never does.
func (r *Runner) tagOrder(ctx context.Context, dir string) (tagOrder, error) {
	output, err := r.Run(ctx, dir, "for-each-ref",
		"--sort=-version:refname", "--format=%(refname:lstrip=2)", strings.TrimSuffix(tagRefPrefix, "/"))
	if err != nil {
		return nil, err
	}

	order := tagOrder{}
	for name := range strings.Lines(string(output)) {
		name = strings.TrimRight(name, "\r\n")
		if name != "" {
			order[name] = len(order)
		}
	}
	return order, nil
}
