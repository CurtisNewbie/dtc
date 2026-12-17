// Seam: Spawn launcher — tmux CLI output parsing, binary resolution and error classification
// against fake executables and a fake login shell.
package spawn

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestNewWindowArgsUseExactSessionTarget(t *testing.T) {
	req := WindowRequest{
		TmuxBinary: "/bin/tmux",
		Session:    "main",
		WindowName: "myhome-12345678",
		WorkDir:    "/work",
		Env:        []string{"TICKETBOX_SESSION_ID=ses_test", "TICKETBOX_PROMPT=p"},
		Command:    `exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID" --prompt "$TICKETBOX_PROMPT"`,
	}
	got := newWindowArgs(req)
	want := []string{
		"new-window",
		"-t", "=main:",
		"-n", "myhome-12345678",
		"-c", "/work",
		"-e", "TICKETBOX_SESSION_ID=ses_test",
		"-e", "TICKETBOX_PROMPT=p",
		`exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID" --prompt "$TICKETBOX_PROMPT"`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("args = %q, want %q", got, want)
	}
}

func writeFakeExecutable(t *testing.T, name, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake executable %s: %v", name, err)
	}
	return path
}

func fakeLoginShell(t *testing.T, pathValue string) string {
	t.Helper()
	shell := writeFakeExecutable(t, "fake-shell", "#!/bin/sh\nprintf 'profile noise\\n'\nprintf '%s\\n' \"$FAKE_LOGIN_PATH\"\n")
	t.Setenv("SHELL", shell)
	t.Setenv("FAKE_LOGIN_PATH", pathValue)
	return shell
}

func TestParseSessionsParsesValidLinesAndSkipsBlankLines(t *testing.T) {
	out := strings.Join([]string{
		"1700000300\t1700000200\t1700000100\tmain",
		"",
		"  \t ",
		" 1700000000 \t\t0\tdev\r",
		"1700000400\t0\t1700000050\tname\twith\ttabs",
	}, "\n")
	got, err := parseSessions(out)
	if err != nil {
		t.Fatalf("parseSessions: %v", err)
	}
	want := []Session{
		{Name: "main", Activity: 1700000300, LastAttached: 1700000200, Created: 1700000100},
		{Name: "dev", Activity: 1700000000, LastAttached: 0, Created: 0},
		{Name: "name\twith\ttabs", Activity: 1700000400, LastAttached: 0, Created: 1700000050},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("sessions = %+v, want %+v", got, want)
	}

	empty, err := parseSessions("\n \r\n")
	if err != nil {
		t.Fatalf("parseSessions blank: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("blank sessions = %#v, want empty non-nil slice", empty)
	}
}

func TestParseSessionsRejectsMalformedTimestampsAndLines(t *testing.T) {
	_, err := parseSessions("abc\t1\t2\tmain")
	if err == nil {
		t.Fatal("malformed timestamp parsed without error")
	}
	if !strings.Contains(err.Error(), "invalid tmux session timestamp") {
		t.Fatalf("error = %v, want invalid timestamp context", err)
	}
	var numErr *strconv.NumError
	if !errors.As(err, &numErr) {
		t.Fatalf("error = %v, want chained *strconv.NumError", err)
	}

	_, err = parseSessions("1\t2\t3")
	if err == nil {
		t.Fatal("malformed line parsed without error")
	}
	if !strings.Contains(err.Error(), "invalid tmux session line") {
		t.Fatalf("error = %v, want invalid line context", err)
	}
}

func TestListSessionsParsesOutputFromFakeTmux(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '100\\t90\\t80\\tmain\\n'\n")
	got, err := SystemLauncher{}.ListSessions(tmux)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	want := []Session{{Name: "main", Activity: 100, LastAttached: 90, Created: 80}}
	if !slices.Equal(got, want) {
		t.Fatalf("sessions = %+v, want %+v", got, want)
	}
}

func TestListSessionsUsesUTF8LocaleForTabOutput(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("LANG", "C")
	tmux := writeFakeExecutable(t, "tmux", `#!/bin/sh
case "$LC_ALL" in
  *[Uu][Tt][Ff]-8|*[Uu][Tt][Ff]8) printf '100\t90\t80\tmain\n' ;;
  *) printf '100_90_80_main\n' ;;
esac
`)
	got, err := SystemLauncher{}.ListSessions(tmux)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	want := []Session{{Name: "main", Activity: 100, LastAttached: 90, Created: 80}}
	if !slices.Equal(got, want) {
		t.Fatalf("sessions = %+v, want %+v", got, want)
	}
}

func TestEffectiveLocaleIsUTF8(t *testing.T) {
	cases := []struct {
		env  []string
		want bool
	}{
		{[]string{"LANG=en_US.UTF-8"}, true},
		{[]string{"LC_CTYPE=UTF-8"}, true},
		{[]string{"LANG=C", "LC_ALL=C.utf8"}, true},
		{[]string{"LANG=C"}, false},
		{[]string{"LANG=en_US.UTF-8", "LC_ALL=C"}, false},
		{[]string{}, false},
	}
	for _, c := range cases {
		if got := effectiveLocaleIsUTF8(c.env); got != c.want {
			t.Fatalf("effectiveLocaleIsUTF8(%q) = %v, want %v", c.env, got, c.want)
		}
	}
}

func TestListSessionsClassifiesNoServerAndSessionErrors(t *testing.T) {
	cases := []struct {
		name    string
		message string
	}{
		{"no server", "no server running on /tmp/tmux-501/default"},
		{"no sessions", "no sessions"},
		{"connect failure", "error connecting to /tmp/tmux-501/default (No such file or directory)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' '"+c.message+"' >&2\nexit 1\n")
			_, err := SystemLauncher{}.ListSessions(tmux)
			if err == nil {
				t.Fatal("ListSessions succeeded, want no-session error")
			}
			if errors.Is(err, ErrToolUnavailable) {
				t.Fatalf("error = %v, want no-session classification", err)
			}
			if !strings.Contains(err.Error(), c.message) {
				t.Fatalf("error = %v, want tmux stderr detail %q", err, c.message)
			}
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("error = %v, want chained *exec.ExitError", err)
			}
		})
	}
}

func TestListSessionsClassifiesCLIErrorAsToolUnavailable(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' 'unknown command: bad' >&2\nexit 1\n")
	_, err := SystemLauncher{}.ListSessions(tmux)
	if err == nil {
		t.Fatal("ListSessions succeeded, want tool-unavailable error")
	}
	if !errors.Is(err, ErrToolUnavailable) {
		t.Fatalf("error = %v, want %v", err, ErrToolUnavailable)
	}
	if !strings.Contains(err.Error(), "unknown command: bad") {
		t.Fatalf("error = %v, want tmux stderr detail", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want chained *exec.ExitError", err)
	}

	_, err = SystemLauncher{}.ListSessions(filepath.Join(t.TempDir(), "missing-tmux"))
	if !errors.Is(err, ErrToolUnavailable) {
		t.Fatalf("missing tmux error = %v, want %v", err, ErrToolUnavailable)
	}
}

func TestListSessionsClassifiesMalformedOutputAsToolUnavailable(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf 'not a session line\\n'\n")
	_, err := SystemLauncher{}.ListSessions(tmux)
	if err == nil {
		t.Fatal("ListSessions succeeded, want tool-unavailable error")
	}
	if !errors.Is(err, ErrToolUnavailable) {
		t.Fatalf("error = %v, want %v", err, ErrToolUnavailable)
	}
	if !strings.Contains(err.Error(), "invalid tmux session line") {
		t.Fatalf("error = %v, want parse error detail", err)
	}
}

func TestNewWindowChainsExecutionError(t *testing.T) {
	tmux := writeFakeExecutable(t, "tmux", "#!/bin/sh\nprintf '%s\\n' \"can't find session\" >&2\nexit 1\n")
	err := SystemLauncher{}.NewWindow(WindowRequest{
		TmuxBinary: tmux,
		Session:    "main",
		WindowName: "myhome-12345678",
		WorkDir:    "/work",
		Command:    "true",
	})
	if err == nil {
		t.Fatal("NewWindow succeeded, want error")
	}
	if !strings.Contains(err.Error(), "tmux new-window failed") || !strings.Contains(err.Error(), "can't find session") {
		t.Fatalf("error = %v, want command context and stderr detail", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want chained *exec.ExitError", err)
	}
}

func TestResolveBinaryFindsExecutableThroughFakeLoginShell(t *testing.T) {
	root := t.TempDir()
	skipDir := filepath.Join(root, "skip")
	if err := os.MkdirAll(filepath.Join(skipDir, "mytool"), 0o755); err != nil {
		t.Fatalf("create directory tool trap: %v", err)
	}
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("create bin dir: %v", err)
	}
	toolPath := filepath.Join(binDir, "mytool")
	if err := os.WriteFile(toolPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write tool: %v", err)
	}
	fakeLoginShell(t, skipDir+string(os.PathListSeparator)+binDir)

	got, err := SystemLauncher{}.ResolveBinary("mytool")
	if err != nil {
		t.Fatalf("ResolveBinary: %v", err)
	}
	if got != toolPath {
		t.Fatalf("resolved = %q, want %q", got, toolPath)
	}

	_, err = SystemLauncher{}.ResolveBinary("absent")
	if err == nil {
		t.Fatal("ResolveBinary absent succeeded, want error")
	}
	if !strings.Contains(err.Error(), "absent was not found in login shell PATH") {
		t.Fatalf("absent error = %v, want missing tool message", err)
	}
}

func TestResolveBinaryChainsLoginShellFailure(t *testing.T) {
	shell := writeFakeExecutable(t, "failing-shell", "#!/bin/sh\nexit 7\n")
	t.Setenv("SHELL", shell)

	_, err := SystemLauncher{}.ResolveBinary("tmux")
	if err == nil {
		t.Fatal("ResolveBinary succeeded, want login shell failure")
	}
	if !strings.Contains(err.Error(), "login shell could not resolve tmux") {
		t.Fatalf("error = %v, want tool context", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %v, want chained *exec.ExitError", err)
	}
}
