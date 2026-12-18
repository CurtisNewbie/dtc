package spawn

import (
	"path/filepath"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

type remarkAgentState struct {
	Running        bool
	TmuxSession    string
	TmuxWindowId   string
	TmuxWindowName string
	Tty            string
	TicketIds      []string
}

func groupRemarkTickets(tickets []ticket.RemarkAgentTicket) map[string][]string {
	groups := make(map[string][]string)
	for _, item := range tickets {
		groups[item.SessionId] = append(groups[item.SessionId], item.TicketId)
	}
	return groups
}

func findOpencodeProcess(processes []AgentProcess, sessionId string) (AgentProcess, bool) {
	if sessionId == "" {
		return AgentProcess{}, false
	}
	for _, process := range processes {
		if processRunsOpencode(process.Args, sessionId) {
			return process, true
		}
	}
	return AgentProcess{}, false
}

func processRunsOpencode(args, sessionId string) bool {
	fields := strings.Fields(args)
	if len(fields) == 0 || filepath.Base(fields[0]) != AgentOpencode {
		return false
	}
	for i := 1; i < len(fields); i++ {
		if fields[i] == "--prompt" {
			break
		}
		if fields[i] == "--session" && i+1 < len(fields) && fields[i+1] == sessionId {
			return true
		}
		if fields[i] == "--session="+sessionId {
			return true
		}
	}
	return false
}

func findAgentWindowForProcess(windows []AgentWindow, process AgentProcess) (AgentWindow, bool) {
	processTty := ttyName(process.Tty)
	for _, window := range windows {
		for _, pane := range window.Panes {
			if process.Pid > 0 && pane.Pid == process.Pid {
				return window, true
			}
			if processTty != "" && ttyName(pane.Tty) == processTty {
				return window, true
			}
		}
	}
	return AgentWindow{}, false
}

func remarkStateChangedTicketIds(previous remarkAgentState, hadPrevious bool, next remarkAgentState) []string {
	if !hadPrevious {
		return append([]string(nil), next.TicketIds...)
	}
	previousIds := make(map[string]bool, len(previous.TicketIds))
	for _, id := range previous.TicketIds {
		previousIds[id] = true
	}
	nextIds := make(map[string]bool, len(next.TicketIds))
	for _, id := range next.TicketIds {
		nextIds[id] = true
	}
	changed := make([]string, 0)
	seen := make(map[string]bool)
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			changed = append(changed, id)
		}
	}
	for _, id := range next.TicketIds {
		if !previousIds[id] {
			add(id)
		}
	}
	for _, id := range previous.TicketIds {
		if !nextIds[id] {
			add(id)
		}
	}
	if previous.Running != next.Running {
		for _, id := range next.TicketIds {
			add(id)
		}
		for _, id := range previous.TicketIds {
			add(id)
		}
	}
	return changed
}
