package git

import (
	"slices"
	"testing"
)

// The refs arrive the way for-each-ref --sort=version:refname prints them:
// every namespace oldest version first.
func TestWithTagsNewestFirst(t *testing.T) {
	t.Parallel()

	got := withTagsNewestFirst([]Ref{
		{Kind: RefBranch, ShortName: "feature"},
		{Kind: RefBranch, ShortName: "main"},
		{Kind: RefRemote, ShortName: "origin/main"},
		{Kind: RefTag, ShortName: "v0.9.0"},
		{Kind: RefTag, ShortName: "v0.10.0"},
		{Kind: RefTag, ShortName: "v0.25.0"},
	})

	want := []string{"feature", "main", "origin/main", "v0.25.0", "v0.10.0", "v0.9.0"}
	if names := shortNames(got); !slices.Equal(names, want) {
		t.Fatalf("refs = %v, want %v", names, want)
	}
}

// Tags among the other refs, as a caller that built the list itself could
// hand them over: what is not a tag keeps its place in line, and the tags
// leave together.
func TestWithTagsNewestFirstKeepsTheRestInOrder(t *testing.T) {
	t.Parallel()

	got := withTagsNewestFirst([]Ref{
		{Kind: RefTag, ShortName: "v1"},
		{Kind: RefBranch, ShortName: "main"},
		{Kind: RefTag, ShortName: "v2"},
		{Kind: RefOther, ShortName: "stash"},
	})

	want := []string{"main", "stash", "v2", "v1"}
	if names := shortNames(got); !slices.Equal(names, want) {
		t.Fatalf("refs = %v, want %v", names, want)
	}
}

func TestParseRefDecorationSendsTagsToTheEnd(t *testing.T) {
	t.Parallel()

	got := parseRefDecoration("HEAD -> main, tag: v0.9.0, tag: v0.10.0, origin/main")
	want := []string{"HEAD -> main", "origin/main", "tag: v0.9.0", "tag: v0.10.0"}
	if !slices.Equal(got, want) {
		t.Fatalf("decoration = %v, want %v", got, want)
	}
}

func TestTagOrderPutsBadgesInTheSidebarsOrder(t *testing.T) {
	t.Parallel()

	sidebar := []Ref{
		{Kind: RefBranch, ShortName: "main"},
		{Kind: RefTag, ShortName: "v0.25.0"},
		{Kind: RefTag, ShortName: "v0.10.0"},
		{Kind: RefTag, ShortName: "v0.9.0"},
		{Kind: RefTag, ShortName: "beta"},
	}
	commits := []Commit{
		{SHA: "several", Refs: []string{
			"HEAD -> main", "origin/main",
			"tag: beta", "tag: v0.9.0", "tag: v0.25.0", "tag: v0.10.0",
		}},
		{SHA: "one", Refs: []string{"topic", "tag: v0.9.0"}},
		{SHA: "none", Refs: []string{"origin/topic"}},
		{SHA: "bare", Refs: []string{}},
	}

	tagOrderOf(sidebar).apply(commits)

	want := [][]string{
		{"HEAD -> main", "origin/main", "tag: v0.25.0", "tag: v0.10.0", "tag: v0.9.0", "tag: beta"},
		{"topic", "tag: v0.9.0"},
		{"origin/topic"},
		{},
	}
	for index, commit := range commits {
		if !slices.Equal(commit.Refs, want[index]) {
			t.Errorf("%s: decoration = %v, want %v", commit.SHA, commit.Refs, want[index])
		}
	}
}

// A tag made between the read of the refs and the walk is on a row and in no
// order yet. It must land somewhere that does not move: after the tags the
// order knows, where git printed it.
func TestTagOrderLeavesUnknownTagsWhereGitPrintedThem(t *testing.T) {
	t.Parallel()

	sidebar := []Ref{
		{Kind: RefTag, ShortName: "v2"},
		{Kind: RefTag, ShortName: "v1"},
	}
	commits := []Commit{{Refs: []string{
		"main", "tag: late-b", "tag: v1", "tag: late-a", "tag: v2",
	}}}

	tagOrderOf(sidebar).apply(commits)

	want := []string{"main", "tag: v2", "tag: v1", "tag: late-b", "tag: late-a"}
	if !slices.Equal(commits[0].Refs, want) {
		t.Fatalf("decoration = %v, want %v", commits[0].Refs, want)
	}
}

// A branch can be called "tag: …" in no repository — git refuses the space —
// but a branch named like a tag is ordinary, and only the decoration that
// says "tag: " is one.
func TestTagOrderDoesNotMoveABranchNamedLikeATag(t *testing.T) {
	t.Parallel()

	sidebar := []Ref{
		{Kind: RefBranch, ShortName: "v2"},
		{Kind: RefTag, ShortName: "v2"},
		{Kind: RefTag, ShortName: "v1"},
	}
	commits := []Commit{{Refs: []string{"v2", "origin/v2", "tag: v1", "tag: v2"}}}

	tagOrderOf(sidebar).apply(commits)

	want := []string{"v2", "origin/v2", "tag: v2", "tag: v1"}
	if !slices.Equal(commits[0].Refs, want) {
		t.Fatalf("decoration = %v, want %v", commits[0].Refs, want)
	}
}

func shortNames(refs []Ref) []string {
	names := make([]string, len(refs))
	for index, ref := range refs {
		names[index] = ref.ShortName
	}
	return names
}
