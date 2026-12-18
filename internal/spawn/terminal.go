package spawn

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/curtisnewbie/miso/errs"
)

type SystemTerminalLauncher struct{}

func NewSystemTerminalLauncher() TerminalLauncher {
	return SystemTerminalLauncher{}
}

func (SystemTerminalLauncher) OpenTerminal(tmuxPath, session, windowId string) error {
	command := terminalShellCommand(tmuxPath, session, windowId)
	script := "tell application \"Terminal\"\nactivate\ndo script \"" + escapeAppleScriptString(command) + "\"\nend tell"
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return errs.Wrapf(err, "Terminal launch failed: %s", detail)
		}
		return errs.Wrapf(err, "Terminal launch failed")
	}
	return nil
}

func (SystemTerminalLauncher) ActivateClient(clientTty string) error {
	tty := ttyName(clientTty)
	if tty == "" {
		return errs.NewErrf("terminal activation failed: empty client tty")
	}
	rows, err := readPSProcesses("-ww", "-t", tty, "-o", "pid=,ppid=,comm=")
	if err != nil {
		return err
	}
	bundle := terminalAppBundlePathFromRows(rows)
	for depth := 0; bundle == "" && depth < 32; depth++ {
		parentPID := firstMissingParent(rows)
		if parentPID == 0 {
			break
		}
		parents, err := readPSProcesses("-ww", "-p", strconv.Itoa(parentPID), "-o", "pid=,ppid=,comm=")
		if err != nil {
			return err
		}
		if len(parents) == 0 {
			break
		}
		rows = append(rows, parents...)
		bundle = terminalAppBundlePathFromRows(rows)
	}
	if bundle == "" {
		return errs.NewErrf("no terminal app found for client tty %s", clientTty)
	}
	out, err := exec.Command("/usr/bin/open", bundle).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return errs.Wrapf(err, "activate terminal app %s failed: %s", bundle, detail)
		}
		return errs.Wrapf(err, "activate terminal app %s failed", bundle)
	}
	return nil
}

func readPSProcesses(args ...string) ([]psProcess, error) {
	out, err := exec.Command("ps", args...).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return nil, errs.Wrapf(err, "ps failed: %s", detail)
		}
		return nil, errs.Wrapf(err, "ps failed")
	}
	return parsePSProcesses(string(out)), nil
}

func firstMissingParent(rows []psProcess) int {
	known := make(map[int]bool, len(rows))
	for _, row := range rows {
		known[row.pid] = true
	}
	for _, row := range rows {
		if row.ppid > 1 && !known[row.ppid] {
			return row.ppid
		}
	}
	return 0
}

func terminalShellCommand(tmuxPath, session, windowId string) string {
	target := "=" + session + ":" + windowId
	sessionTarget := "=" + session
	return shellQuote(tmuxPath) + " select-window -t " + shellQuote(target) +
		" ';' attach-session -t " + shellQuote(sessionTarget)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func escapeAppleScriptString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}

type psProcess struct {
	pid  int
	ppid int
	comm string
}

var psProcessLine = regexp.MustCompile(`^\s*(\d+)\s+(\d+)\s+(.*?)\s*$`)

func ttyName(clientTty string) string {
	return strings.TrimPrefix(strings.TrimSpace(clientTty), "/dev/")
}

func parsePSProcesses(out string) []psProcess {
	rows := make([]psProcess, 0)
	for _, line := range strings.Split(out, "\n") {
		match := psProcessLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		pid, pidErr := strconv.Atoi(match[1])
		ppid, ppidErr := strconv.Atoi(match[2])
		if pidErr != nil || ppidErr != nil {
			continue
		}
		rows = append(rows, psProcess{pid: pid, ppid: ppid, comm: match[3]})
	}
	return rows
}

func terminalAppBundlePath(out string) string {
	return terminalAppBundlePathFromRows(parsePSProcesses(out))
}

func terminalAppBundlePathFromRows(rows []psProcess) string {
	byPID := make(map[int]psProcess, len(rows))
	for _, row := range rows {
		byPID[row.pid] = row
	}
	for _, start := range rows {
		seen := make(map[int]bool)
		current := start
		for {
			if seen[current.pid] {
				break
			}
			seen[current.pid] = true
			if bundle := appBundlePathFromComm(current.comm); bundle != "" {
				return bundle
			}
			if current.ppid <= 1 {
				break
			}
			parent, ok := byPID[current.ppid]
			if !ok {
				break
			}
			current = parent
		}
	}
	return ""
}

func appBundlePathFromComm(comm string) string {
	comm = strings.TrimSpace(comm)
	if !strings.HasPrefix(comm, "/") {
		return ""
	}
	for offset := 0; offset < len(comm); {
		idx := strings.Index(comm[offset:], ".app")
		if idx < 0 {
			return ""
		}
		end := offset + idx + len(".app")
		if end == len(comm) || comm[end] == '/' {
			return comm[:end]
		}
		offset = end
	}
	return ""
}
