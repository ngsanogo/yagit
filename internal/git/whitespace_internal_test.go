package git

import (
	"slices"
	"strings"
	"testing"
)

func TestParseNumstatReadsEachShapeGitWrites(t *testing.T) {
	t.Parallel()

	output := "3\t1\tsrc/main.go\x00" +
		"0\t0\t\x00old name.txt\x00new\tname.txt\x00" +
		"-\t-\tlogo.png\x00" +
		"0\t0\tscript.sh\x00" +
		"2\t2\t\x00a.txt\x00b.txt\x00"

	paths, err := parseNumstat([]byte(output))
	if err != nil {
		t.Fatalf("parseNumstat: %v", err)
	}

	expected := []changedPath{
		{Path: "src/main.go", Changed: true},
		// A pure rename moves no line, and the names keep their tab: -z
		// is what makes that a name rather than a field separator.
		{Path: "new\tname.txt", OldPath: "old name.txt", Changed: false},
		// git does not count a binary file's lines; it still changed.
		{Path: "logo.png", Changed: true},
		// A mode change alone.
		{Path: "script.sh", Changed: false},
		{Path: "b.txt", OldPath: "a.txt", Changed: true},
	}
	if !slices.Equal(paths, expected) {
		t.Errorf("parseNumstat read\n%+v\nexpected\n%+v", paths, expected)
	}
}

func TestParseNumstatOfNothingIsNothing(t *testing.T) {
	t.Parallel()

	paths, err := parseNumstat(nil)
	if err != nil || len(paths) != 0 {
		t.Errorf("parseNumstat(nil) = %v, %v; expected no path and no error", paths, err)
	}
}

func TestParseNumstatRefusesATruncatedEntry(t *testing.T) {
	t.Parallel()

	for _, output := range []string{
		"3\t1",
		"3\t1\tsrc/main.go",
		"0\t0\t\x00old.txt",
		"0\t0\t\x00old.txt\x00",
		"0\t0\t\x00\x00new.txt\x00",
	} {
		if paths, err := parseNumstat([]byte(output)); err == nil {
			t.Errorf("parseNumstat(%q) = %+v; expected a refusal", output, paths)
		}
	}
}

func FuzzParseNumstatNeverPanics(f *testing.F) {
	f.Add([]byte("3\t1\tsrc/main.go\x00"))
	f.Add([]byte("0\t0\t\x00old\x00new\x00"))
	f.Add([]byte("-\t-\tlogo.png\x00"))

	f.Fuzz(func(t *testing.T, output []byte) {
		paths, err := parseNumstat(output)
		if err != nil {
			return
		}
		for _, path := range paths {
			if path.Path == "" {
				t.Errorf("parseNumstat(%q) answered an entry with no path: %+v", output, paths)
			}
		}
	})
}

func TestMarkWhitespaceOnlyKeepsEveryPathTheCountLists(t *testing.T) {
	t.Parallel()

	hunk := []Hunk{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}}
	patch := []FileDiff{
		{Path: "real.go", Hunks: hunk},
		{Path: "moved.go", OldPath: "was.go", Hunks: []Hunk{}},
		{Path: "renamed.go", OldPath: "before.go", Hunks: []Hunk{}},
		{Path: "logo.png", Binary: true, Hunks: []Hunk{}},
		{Path: "script.sh", OldMode: "100644", NewMode: "100755", Hunks: []Hunk{}},
	}
	counts := []changedPath{
		{Path: "real.go", Changed: true},
		{Path: "indented.go", Changed: true},
		{Path: "moved.go", OldPath: "was.go", Changed: true},
		{Path: "renamed.go", OldPath: "before.go", Changed: false},
		{Path: "logo.png", Changed: true},
		{Path: "script.sh", Changed: false},
	}

	complete := markWhitespaceOnly(patch, counts)

	var got []string
	for _, file := range complete {
		mark := ""
		if file.WhitespaceOnly {
			mark = " (whitespace)"
		}
		got = append(got, file.Path+mark)
	}
	expected := []string{
		"real.go",
		// Dropped by --ignore-all-space, header and all.
		"indented.go (whitespace)",
		// Kept for its rename, with its reindent hidden.
		"moved.go (whitespace)",
		"renamed.go",
		"logo.png",
		"script.sh",
	}
	if !slices.Equal(got, expected) {
		t.Errorf("markWhitespaceOnly answered\n%s\nexpected\n%s",
			strings.Join(got, "\n"), strings.Join(expected, "\n"))
	}
	if complete[1].Hunks == nil {
		t.Error("a file listed only by the count has nil hunks, which the wire sends as null")
	}
}

func TestMarkWhitespaceOnlyNeverDropsAFileTheCountMissed(t *testing.T) {
	t.Parallel()

	complete := markWhitespaceOnly([]FileDiff{{Path: "kept.go"}}, nil)
	if len(complete) != 1 || complete[0].Path != "kept.go" || complete[0].WhitespaceOnly {
		t.Errorf("markWhitespaceOnly with no count answered %+v; expected the patch unchanged", complete)
	}
}
