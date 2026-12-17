package spawn

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/curtisnewbie/miso/errs"
)

const sessionListFormat = "#{session_activity}\t#{session_last_attached}\t#{session_created}\t#{session_name}"

type SystemLauncher struct{}

func NewSystemLauncher() Launcher {
	return SystemLauncher{}
}

func (SystemLauncher) ResolveBinary(tool string) (string, error) {
	cmd := exec.Command(loginShell(), "-lic", `printf '%s\n' "$PATH"`)
	cmd.Env = os.Environ()
	out, err := cmd.Output()
	if err != nil {
		return "", errs.Wrapf(err, "login shell could not resolve %s", tool)
	}
	lines := strings.Split(strings.TrimRight(string(out), "\r\n"), "\n")
	pathValue := strings.TrimRight(lines[len(lines)-1], "\r")
	if pathValue == "" {
		return "", errs.NewErrf("login shell PATH is empty while resolving %s", tool)
	}
	resolved, ok := findExecutable(tool, pathValue)
	if !ok {
		return "", errs.NewErrf("%s was not found in login shell PATH", tool)
	}
	return resolved, nil
}

func loginShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	return "/bin/sh"
}

func findExecutable(tool, pathValue string) (string, bool) {
	for _, dir := range filepath.SplitList(pathValue) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, tool)
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate, true
		}
	}
	return "", false
}

func (SystemLauncher) ListSessions(tmuxPath string) ([]Session, error) {
	cmd := exec.Command(tmuxPath, "list-sessions", "-F", sessionListFormat)
	cmd.Env = tmuxEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && isNoTmuxSessionOutput(detail) {
			return nil, errs.Wrapf(exitErr, "tmux reports no session: %s", detail)
		}
		if detail != "" {
			return nil, errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "tmux list-sessions failed: %s", detail)
		}
		return nil, errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "tmux list-sessions failed")
	}
	sessions, err := parseSessions(string(out))
	if err != nil {
		return nil, errs.WrapErrfCode(err, ErrToolUnavailable.Code(), "tmux list-sessions output could not be parsed")
	}
	return sessions, nil
}

func tmuxEnv() []string {
	env := os.Environ()
	if effectiveLocaleIsUTF8(env) {
		return env
	}
	locale := "C.UTF-8"
	if runtime.GOOS == "darwin" {
		locale = "en_US.UTF-8"
	}
	return append(env, "LC_ALL="+locale)
}

func effectiveLocaleIsUTF8(env []string) bool {
	values := make(map[string]string, 3)
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		switch key {
		case "LC_ALL", "LC_CTYPE", "LANG":
			values[key] = value
		}
	}
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if value := values[key]; value != "" {
			lower := strings.ToLower(value)
			return strings.Contains(lower, "utf-8") || strings.Contains(lower, "utf8")
		}
	}
	return false
}

func isNoTmuxSessionOutput(out string) bool {
	lower := strings.ToLower(out)
	return strings.Contains(lower, "no server running") ||
		strings.Contains(lower, "no sessions") ||
		strings.Contains(lower, "error connecting")
}

func (SystemLauncher) NewWindow(req WindowRequest) error {
	cmd := exec.Command(req.TmuxBinary, newWindowArgs(req)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return errs.Wrapf(err, "tmux new-window failed: %s", detail)
		}
		return errs.Wrapf(err, "tmux new-window failed")
	}
	return nil
}

func newWindowArgs(req WindowRequest) []string {
	args := []string{"new-window", "-t", "=" + req.Session + ":", "-n", req.WindowName, "-c", req.WorkDir}
	for _, env := range req.Env {
		args = append(args, "-e", env)
	}
	return append(args, req.Command)
}

func parseSessions(out string) ([]Session, error) {
	sessions := make([]Session, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			return nil, errs.NewErrf("invalid tmux session line %q", line)
		}
		activity, err := parseSessionTime(parts[0])
		if err != nil {
			return nil, err
		}
		lastAttached, err := parseSessionTime(parts[1])
		if err != nil {
			return nil, err
		}
		created, err := parseSessionTime(parts[2])
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, Session{
			Name:         parts[3],
			Activity:     activity,
			LastAttached: lastAttached,
			Created:      created,
		})
	}
	return sessions, nil
}

func parseSessionTime(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errs.Wrapf(err, "invalid tmux session timestamp %q", value)
	}
	return n, nil
}
