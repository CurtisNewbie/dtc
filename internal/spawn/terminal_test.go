// Seam: Spawn terminal launcher — client tty naming and terminal app bundle discovery from
// `ps -ww -t <tty> -o pid=,ppid=,comm=` process rows.
package spawn

import (
	"strings"
	"testing"
)

func TestTtyNameStripsDevPrefixAndTrimsWhitespace(t *testing.T) {
	cases := map[string]string{
		"/dev/ttys000":   "ttys000",
		" /dev/ttys001 ": "ttys001",
		"ttys002":        "ttys002",
		"/dev/pts/0":     "pts/0",
		"  ":             "",
	}
	for input, want := range cases {
		if got := ttyName(input); got != want {
			t.Fatalf("ttyName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestTerminalAppBundlePathFindsAppOnProcessAncestry(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want string
	}{
		{
			name: "ghostty",
			out: strings.Join([]string{
				"2695 2696 /usr/bin/login",
				"2696 2695 -/bin/bash",
				"2686 1 /Applications/Ghostty.app/Contents/MacOS/ghostty",
			}, "\n"),
			want: "/Applications/Ghostty.app",
		},
		{
			name: "terminal",
			out: strings.Join([]string{
				"502 501 -/bin/zsh",
				"501 500 /usr/bin/login",
				"500 1 /System/Applications/Utilities/Terminal.app/Contents/MacOS/Terminal",
			}, "\r\n"),
			want: "/System/Applications/Utilities/Terminal.app",
		},
		{
			name: "app path with spaces ending at process comm",
			out:  "900 1 /Applications/My App.app/Contents/MacOS/My App",
			want: "/Applications/My App.app",
		},
		{
			name: "bundle path without executable suffix",
			out:  "901 1 /Applications/iTerm.app",
			want: "/Applications/iTerm.app",
		},
		{
			name: "no app bundle on ancestry",
			out: strings.Join([]string{
				"10 1 /sbin/launchd",
				"11 10 /usr/bin/ssh",
				"12 11 -/bin/sh",
			}, "\n"),
			want: "",
		},
		{
			name: "app substring that is not a bundle suffix",
			out:  "20 1 /usr/bin/application.apple/mac",
			want: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := terminalAppBundlePath(c.out); got != c.want {
				t.Fatalf("terminalAppBundlePath() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestAppBundlePathRequiresAbsoluteAppSuffix(t *testing.T) {
	cases := map[string]string{
		"/Applications/Ghostty.app/Contents/MacOS/ghostty": "/Applications/Ghostty.app",
		"/Applications/Ghostty.app":                        "/Applications/Ghostty.app",
		"Applications/Ghostty.app/Contents/MacOS/ghostty":  "",
		"/usr/bin/foo.apple":                               "",
		"/Applications/Foo.app.bak/Contents/MacOS/Foo":     "",
		"": "",
	}
	for input, want := range cases {
		if got := appBundlePathFromComm(input); got != want {
			t.Fatalf("appBundlePathFromComm(%q) = %q, want %q", input, got, want)
		}
	}
}
