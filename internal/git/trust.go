package git

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"
)

// A repository's own config can name programs, and git runs them: opening a
// repository is trusting its .git/config the way `cd` into it and running git
// is. That is the model, and refusing such a repository is not yagit's call —
// a configured filter or signing program is somebody's ordinary setup. What a
// client can do is say so, once, for a repository that arrived with settings
// its user may never have written: unpacked from an archive, copied from
// another machine.

// ExecutableSetting is one key of a repository's own config that names a
// program git runs.
type ExecutableSetting struct {
	Key string `json:"key"`

	// Value is shortened to settingValueLimit characters: it is drawn in a
	// sentence, and a command line can be as long as its author liked.
	Value string `json:"value"`
}

const settingValueLimit = 80

// LocalExecutableSettings lists the settings of the repository's own config
// that name a program git runs, in the order git reads them.
//
// `--includes` because the default for `--local` is to ignore include.path,
// and a one-line .git/config pointing at a file of its own is the same
// settings one step removed.
func (r *Runner) LocalExecutableSettings(ctx context.Context, dir string) ([]ExecutableSetting, error) {
	output, err := r.Run(ctx, dir, "config", "--local", "--includes", "--list", "-z")
	if err != nil {
		return nil, err
	}
	return executableSettings(output), nil
}

func executableSettings(output []byte) []ExecutableSetting {
	settings := []ExecutableSetting{}
	for _, record := range strings.Split(string(output), fieldSeparator) {
		if record == "" {
			continue
		}
		// `key\nvalue`, or the key alone for a setting written with no `=`,
		// which git reads as boolean true.
		key, value, _ := strings.Cut(record, "\n")
		if !namesProgram(key, value) {
			continue
		}
		settings = append(settings, ExecutableSetting{Key: key, Value: shortenSetting(value)})
	}
	return settings
}

// namesProgram says a setting makes git run something.
//
// Left out on purpose: core.pager and core.editor, which the environment yagit
// gives git overrides (GIT_PAGER, GIT_EDITOR); diff.external and textconv
// drivers, which every diff yagit asks for turns off; merge.tool and
// diff.tool, which run only when somebody asks for that tool by name.
func namesProgram(key, value string) bool {
	if value == "" {
		// Empty clears a list (credential.helper) or means "unset".
		return false
	}
	section, name := splitConfigKey(key)
	switch section + "." + name {
	case "core.fsmonitor":
		// A boolean picks git's own daemon or none; anything else is a hook
		// command to run on every status.
		return !isConfigBoolean(value)
	case "core.sshcommand", "core.hookspath", "core.askpass", "core.gitproxy":
		return true
	case "gpg.program", "gpg.defaultkeycommand":
		// gpg.program, gpg.ssh.program, gpg.x509.program and
		// gpg.ssh.defaultKeyCommand: a signing format is a subsection.
		return true
	case "credential.helper":
		// credential.helper and credential.<url>.helper.
		return !isBuiltinCredentialHelper(value)
	case "filter.clean", "filter.smudge", "filter.process":
		// Run over the work tree's files when .gitattributes selects them,
		// and .gitattributes comes with the repository.
		return true
	case "merge.driver":
		// merge.<driver>.driver, selected the same way.
		return true
	case "remote.uploadpack", "remote.receivepack":
		// Run on this machine when the remote is a local path.
		return true
	}
	return false
}

// splitConfigKey cuts `section[.subsection].name` into its two lowercased
// ends. The subsection between them can hold dots of its own — a URL, a
// filter's name — so the name is cut at the last dot, never the second.
func splitConfigKey(key string) (section, name string) {
	first := strings.IndexByte(key, '.')
	if first < 0 {
		return key, ""
	}
	return key[:first], key[strings.LastIndexByte(key, '.')+1:]
}

func isConfigBoolean(value string) bool {
	switch strings.ToLower(value) {
	case "true", "false", "yes", "no", "on", "off", "1", "0":
		return true
	}
	return false
}

// builtinCredentialHelpers are the helpers git and the common platform
// packages ship. A value of `store --file=…` is still the store helper, so the
// first word is what is compared.
var builtinCredentialHelpers = []string{
	"cache", "store", "osxkeychain", "wincred", "libsecret", "manager", "manager-core",
}

func isBuiltinCredentialHelper(value string) bool {
	fields := strings.Fields(value)
	return len(fields) > 0 && slices.Contains(builtinCredentialHelpers, fields[0])
}

func shortenSetting(value string) string {
	if utf8.RuneCountInString(value) <= settingValueLimit {
		return value
	}
	runes := []rune(value)
	return string(runes[:settingValueLimit-1]) + "…"
}
