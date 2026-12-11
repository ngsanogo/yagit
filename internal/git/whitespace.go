package git

import (
	"bytes"
	"context"
	"fmt"
)

// Whitespace says whether a diff shows the changes made of whitespace alone.
//
// Hiding them is how a reindented block reads as the one line that really
// changed around it. git does it with --ignore-all-space, and does it by
// leaving out more than the lines: a file whose only change is whitespace
// drops out of the patch altogether, header and all, and so does its line in
// --raw and --name-status. A pane that drew what came back would list fewer
// files than the commit touched, so a hidden read is always paired with a
// count taken without the switch (see markWhitespaceOnly).
type Whitespace string

const (
	// ShowWhitespace is the diff as git prints it. The zero value.
	ShowWhitespace Whitespace = ""

	// HideWhitespace leaves out every change made of whitespace alone.
	HideWhitespace Whitespace = "hide"
)

// switches is what the setting adds to a diff command.
//
// --ignore-all-space rather than --ignore-space-change: the second still shows
// `f(a,b)` becoming `f(a, b)`, a line a formatter rewrote and nobody did.
func (w Whitespace) switches() []string {
	if w == HideWhitespace {
		return []string{"--ignore-all-space"}
	}
	return nil
}

// numstatArgs read how many lines each path gained and lost, with the same
// pairing of renames as the patch they complete. --no-textconv for the same
// reason as on the patch: the count has to be of the bytes, not of a
// rendering of them.
var numstatArgs = []string{"--no-textconv", "--find-renames", "--numstat", "-z"}

// countChanges runs a `--numstat -z` read and parses it. Capped like the
// patch it completes: a commit can touch more paths than anyone reads.
func (r *Runner) countChanges(ctx context.Context, dir string, args []string) ([]changedPath, error) {
	output, err := r.Exec(ctx, Command{Dir: dir, Args: args, MaxOutput: maxDiffBytes})
	if err != nil {
		return nil, err
	}
	return parseNumstat(output)
}

// changedPath is one entry of `--numstat -z`.
type changedPath struct {
	Path    string
	OldPath string

	// Changed says lines were added or removed, or that the file is binary
	// and git did not count them. A pure rename and a mode change count none.
	Changed bool
}

// parseNumstat reads `--numstat -z`.
//
// Each entry is `added TAB removed TAB` and then the path and a NUL — or, for
// a rename or a copy, an empty path, a NUL, and the two names each ended by a
// NUL. A binary file counts `-` on both sides. The paths are raw bytes: -z is
// what keeps a name holding a tab or a newline from being read as two.
func parseNumstat(output []byte) ([]changedPath, error) {
	var paths []changedPath
	rest := output
	for len(rest) > 0 {
		added, after, ok := bytes.Cut(rest, []byte{'\t'})
		if !ok {
			return nil, fmt.Errorf("unreadable numstat entry %q: no count of added lines", rest)
		}
		removed, after, ok := bytes.Cut(after, []byte{'\t'})
		if !ok {
			return nil, fmt.Errorf("unreadable numstat entry %q: no count of removed lines", rest)
		}
		changed := !isZeroCount(added) || !isZeroCount(removed)

		name, after, ok := bytes.Cut(after, []byte{0})
		if !ok {
			return nil, fmt.Errorf("unreadable numstat entry %q: its path is not ended", rest)
		}
		if len(name) > 0 {
			paths = append(paths, changedPath{Path: string(name), Changed: changed})
			rest = after
			continue
		}

		from, after, ok := bytes.Cut(after, []byte{0})
		if !ok {
			return nil, fmt.Errorf("unreadable numstat entry %q: a rename with no old name", rest)
		}
		to, after, ok := bytes.Cut(after, []byte{0})
		if !ok || len(from) == 0 || len(to) == 0 {
			return nil, fmt.Errorf("unreadable numstat entry %q: a rename with no new name", rest)
		}
		paths = append(paths, changedPath{Path: string(to), OldPath: string(from), Changed: changed})
		rest = after
	}
	return paths, nil
}

// isZeroCount says a numstat count is "0". Anything else — a number, or the
// `-` of a binary file — is a change.
func isZeroCount(count []byte) bool {
	return len(count) == 1 && count[0] == '0'
}

// markWhitespaceOnly completes a patch read with whitespace hidden from the
// count of the same comparison read without it.
//
// Every path the count lists comes back, in its order, which is git's order
// for the patch too. A path the patch left out changed whitespace alone, and
// so did one it kept without a hunk while the count says its lines moved: a
// rename whose content was only reindented keeps its header and loses its
// hunks. A pure rename and a mode change count nothing, and are what the
// patch says they are.
func markWhitespaceOnly(files []FileDiff, counts []changedPath) []FileDiff {
	byPath := make(map[string]int, len(files))
	for index, file := range files {
		byPath[file.Path] = index
	}

	complete := make([]FileDiff, 0, max(len(files), len(counts)))
	placed := make([]bool, len(files))
	for _, count := range counts {
		index, found := byPath[count.Path]
		if !found {
			complete = append(complete, FileDiff{
				Path:           count.Path,
				OldPath:        count.OldPath,
				Hunks:          []Hunk{},
				WhitespaceOnly: true,
			})
			continue
		}
		file := files[index]
		placed[index] = true
		if count.Changed && len(file.Hunks) == 0 && !file.Binary {
			file.WhitespaceOnly = true
		}
		complete = append(complete, file)
	}

	// The two reads are of the same comparison, so nothing should be left.
	// A file one of them saw and the other did not is still a file the
	// comparison holds, and dropping it is the one wrong answer.
	for index, file := range files {
		if !placed[index] {
			complete = append(complete, file)
		}
	}
	return complete
}
