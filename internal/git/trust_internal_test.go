package git

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNamesProgram(t *testing.T) {
	t.Parallel()

	cases := []struct {
		key, value string
		want       bool
	}{
		{"core.fsmonitor", "/opt/hook/fsmonitor", true},
		{"core.fsmonitor", "true", false},
		{"core.fsmonitor", "false", false},
		{"core.fsmonitor", "Off", false},
		{"core.fsmonitor", "0", false},
		{"core.fsmonitor", "", false},
		{"core.sshcommand", "ssh -i key", true},
		{"core.hookspath", "tools/hooks", true},
		{"core.askpass", "/usr/bin/askpass", true},
		{"core.pager", "less", false},
		{"core.editor", "vi", false},
		{"core.filemode", "true", false},
		{"gpg.program", "gpg2", true},
		{"gpg.ssh.program", "ssh-keygen", true},
		{"gpg.x509.program", "gpgsm", true},
		{"gpg.ssh.defaultkeycommand", "ssh-add -L", true},
		{"gpg.format", "ssh", false},
		{"credential.helper", "store", false},
		{"credential.helper", "store --file=/srv/creds", false},
		{"credential.helper", "osxkeychain", false},
		{"credential.helper", "manager-core", false},
		{"credential.helper", "", false},
		{"credential.helper", "!f() { echo password=x; }; f", true},
		{"credential.helper", "/opt/helper", true},
		{"credential.https://example.org.helper", "custom", true},
		{"credential.https://example.org.username", "someone", false},
		{"filter.lfs.clean", "git-lfs clean -- %f", true},
		{"filter.a.b.smudge", "cat", true},
		{"filter.lfs.process", "git-lfs filter-process", true},
		{"filter.lfs.required", "true", false},
		{"merge.ours.driver", "true", true},
		{"merge.ff", "only", false},
		{"remote.origin.uploadpack", "/opt/upload", true},
		{"remote.origin.url", "https://example.org/r.git", false},
		{"diff.external", "difftool", false},
		{"diff.pdf.textconv", "pdftotext", false},
		{"fsmonitor", "x", false},
	}
	for _, tc := range cases {
		if got := namesProgram(tc.key, tc.value); got != tc.want {
			t.Errorf("namesProgram(%q, %q) = %v, want %v", tc.key, tc.value, got, tc.want)
		}
	}
}

func TestExecutableSettingsReadsGitConfigRecords(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", 200)
	output := "core.bare\nfalse\x00" +
		// A key written with no `=` is boolean true and has no value line.
		"core.fsmonitor\x00" +
		"core.fsmonitor\n/opt/hook\x00" +
		"filter.big.clean\n" + long + "\x00"

	settings := executableSettings([]byte(output))
	if len(settings) != 2 {
		t.Fatalf("settings = %+v, want two", settings)
	}
	if settings[0] != (ExecutableSetting{Key: "core.fsmonitor", Value: "/opt/hook"}) {
		t.Errorf("first = %+v", settings[0])
	}
	if settings[1].Key != "filter.big.clean" {
		t.Errorf("second key = %q", settings[1].Key)
	}
	if n := utf8.RuneCountInString(settings[1].Value); n != settingValueLimit {
		t.Errorf("long value kept %d characters, want %d", n, settingValueLimit)
	}
	if !strings.HasSuffix(settings[1].Value, "…") {
		t.Errorf("a shortened value says so: %q", settings[1].Value)
	}
}

func TestExecutableSettingsIsNeverNil(t *testing.T) {
	t.Parallel()

	if settings := executableSettings(nil); settings == nil {
		t.Fatal("no output must read as an empty list, not nil")
	}
}

func FuzzExecutableSettingsNeverPanics(f *testing.F) {
	f.Add([]byte("core.fsmonitor\n/opt/hook\x00"))
	f.Add([]byte("core.fsmonitor\x00filter..clean\nx\x00"))
	f.Add([]byte(".\n\x00credential.helper\n \x00"))
	f.Fuzz(func(t *testing.T, output []byte) {
		for _, setting := range executableSettings(output) {
			if utf8.RuneCountInString(setting.Value) > settingValueLimit {
				t.Fatalf("value longer than the limit: %q", setting.Value)
			}
		}
	})
}
