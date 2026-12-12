package git_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/ngsanogo/yagit/internal/git"
)

func TestParseCleanPreviewReadsEveryShapeGitWrites(t *testing.T) {
	t.Parallel()

	output := strings.Join([]string{
		"Would remove *",
		"Would remove build/",
		`Would remove "caf\303\251.txt"`,
		`Would remove "tab\tname"`,
		`Would remove "we\"ird"`,
		"Would remove trailing ",
		"Would skip repository nested/",
	}, "\n") + "\n"

	paths, err := git.ParseCleanPreview([]byte(output))
	if err != nil {
		t.Fatalf("ParseCleanPreview: %v", err)
	}

	// The space after "trailing" is part of the name: trimming it would point
	// the clean at a file that does not exist, or at one nobody chose.
	want := []string{"*", "build/", "café.txt", "tab\tname", `we"ird`, "trailing "}
	if !slices.Equal(paths, want) {
		t.Errorf("paths = %q, want %q", paths, want)
	}
}

func TestParseCleanPreviewOfNothingIsAnEmptyList(t *testing.T) {
	t.Parallel()

	paths, err := git.ParseCleanPreview(nil)
	if err != nil {
		t.Fatalf("ParseCleanPreview: %v", err)
	}
	if paths == nil || len(paths) != 0 {
		t.Errorf("paths = %#v, want an empty, non-nil list", paths)
	}
}

// A line the parser does not know is a path the user would not be shown.
func TestParseCleanPreviewRefusesALineItCannotRead(t *testing.T) {
	t.Parallel()

	for _, output := range []string{
		"Would remove a.txt\nSupprimerait b.txt\n",
		`Would remove "unterminated` + "\n",
	} {
		if paths, err := git.ParseCleanPreview([]byte(output)); err == nil {
			t.Errorf("ParseCleanPreview(%q) = %q, expected a refusal", output, paths)
		}
	}
}

// FuzzParseCleanPreviewPathsSurviveTheTrip: a name git writes plainly comes
// back byte for byte, one path per line.
func FuzzParseCleanPreviewPathsSurviveTheTrip(f *testing.F) {
	f.Add("a.txt", "build/")
	f.Add("page/[id].tsx", "report(final).md")
	f.Add("trailing ", " leading")
	f.Add("*", "?")

	f.Fuzz(func(t *testing.T, first, second string) {
		for _, name := range []string{first, second} {
			// git quotes a name holding any of these, and a quoted name is
			// covered by the unquoting tests; an empty one it never writes.
			if name == "" || strings.ContainsAny(name, "\"\\\n") || strings.HasPrefix(name, `"`) ||
				strings.IndexFunc(name, func(r rune) bool { return r < 0x20 || r >= 0x7f }) >= 0 {
				return
			}
		}

		output := "Would remove " + first + "\nWould remove " + second + "\n"
		paths, err := git.ParseCleanPreview([]byte(output))
		if err != nil {
			t.Fatalf("ParseCleanPreview(%q): %v", output, err)
		}
		if want := []string{first, second}; !slices.Equal(paths, want) {
			t.Fatalf("paths = %q, want %q", paths, want)
		}
	})
}

func FuzzParseCleanPreviewNeverPanics(f *testing.F) {
	f.Add([]byte("Would remove a\nWould skip repository b/\n"))
	f.Add([]byte(`Would remove "\303"` + "\n"))
	f.Add([]byte(`Would remove "\` + "\n"))

	f.Fuzz(func(t *testing.T, output []byte) {
		paths, err := git.ParseCleanPreview(output)
		if err != nil {
			return
		}
		for _, path := range paths {
			if path == "" {
				t.Fatalf("an empty path came out of %q", output)
			}
		}
	})
}
