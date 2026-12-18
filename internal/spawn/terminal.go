package spawn

import (
	"os/exec"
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
