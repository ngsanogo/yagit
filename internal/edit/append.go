package edit

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

// ErrNotOneLine: what was to be appended is empty or spans several lines.
var ErrNotOneLine = errors.New("this is not one line of text")

// newFileMode is a file this package creates rather than replaces: readable by
// everyone, as git itself would check it out, and not executable.
const newFileMode fs.FileMode = 0o644

// HoldsLine reports whether text, with its endings normalised, has line as
// one of its lines.
func HoldsLine(text, line string) bool {
	for existing := range strings.SplitSeq(text, "\n") {
		if existing == line {
			return true
		}
	}
	return false
}

// AppendLine adds line to the end of a text file, and creates the file when
// there is none.
//
// A line already in the file is left where it is and added reports false:
// asking twice for the same thing must not leave two copies of it. The file
// keeps the line endings it had, and a last line without its newline gets one
// first, so the new line never runs on from the old.
func AppendLine(location Location, relPath, line string) (File, bool, error) {
	if line == "" || strings.ContainsAny(line, "\r\n\x00") {
		return File{}, false, fmt.Errorf("%q: %w", line, ErrNotOneLine)
	}

	root, name, err := location.open(relPath)
	if err != nil {
		return File{}, false, err
	}
	defer release(root)

	current, err := readThrough(root, name, relPath)
	if errors.Is(err, fs.ErrNotExist) {
		body := []byte(line + "\n")
		if err := writeAtomically(root, name, body, newFileMode); err != nil {
			return File{}, false, err
		}
		return File{
			Path:        relPath,
			Text:        string(body),
			Fingerprint: fingerprint(body),
			EOL:         EOLUnix,
			Bytes:       len(body),
		}, true, nil
	}
	if err != nil {
		return File{}, false, err
	}

	if HoldsLine(current.Text, line) {
		return current, false, nil
	}

	text := current.Text
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	text += line + "\n"
	body := []byte(restore(text, current.EOL))
	if len(body) > MaxFileBytes {
		return File{}, false, fmt.Errorf("%s would be %d bytes, over the %d this package will hold: %w",
			relPath, len(body), MaxFileBytes, ErrTooLarge)
	}

	info, err := root.Stat(name)
	if err != nil {
		return File{}, false, fmt.Errorf("cannot inspect %s: %w", relPath, err)
	}
	if err := writeAtomically(root, name, body, info.Mode().Perm()); err != nil {
		return File{}, false, err
	}

	appended := current
	appended.Text, _, appended.MixedEOL = normalise(string(body))
	appended.Fingerprint = fingerprint(body)
	appended.Bytes = len(body)
	return appended, true, nil
}
