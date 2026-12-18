package spawn

import (
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	ActionTmux     = "tmux"
	ActionTerminal = "terminal"
)

const (
	ErrCodeAgentNotAttached = "AGENT_NOT_ATTACHED"
	ErrCodeAgentNotRunning  = "AGENT_NOT_RUNNING"
	ErrCodeAgentShowFailed  = "AGENT_SHOW_FAILED"
)

type ShowResult struct {
	Action string `json:"action"`
}

func requireTicketId(ticketId string) (string, error) {
	id := strings.TrimSpace(ticketId)
	if id == "" {
		return "", codedErr(ErrCodeValidationFailed, "Ticket id is required")
	}
	return id, nil
}

func ShowAgent(rail miso.Rail, db *gorm.DB, ticketId string, launcher Launcher, terminal TerminalLauncher, checker *Checker) (ShowResult, error) {
	id, err := requireTicketId(ticketId)
	if err != nil {
		return ShowResult{}, err
	}
	if checker == nil {
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent status is unavailable")
	}
	if terminal == nil {
		return ShowResult{}, codedErr(ErrCodeAgentShowFailed, "Terminal is unavailable")
	}
	spawn, attached, err := ticket.FindAgentSpawn(rail, db, id)
	if err != nil {
		return ShowResult{}, err
	}
	if !attached {
		return ShowResult{}, codedErr(ErrCodeAgentNotAttached, "Ticket %s has no Agent Attachment", id)
	}
	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "tmux is unavailable: %v", err)
	}
	if !checker.Running(spawn.RecordId) {
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent for ticket %s is not running", id)
	}
	windows, err := launcher.ListWindows(tmuxPath)
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to list tmux windows: %v", err)
	}
	if !liveWindowKeys(windows)[windowKey(spawn.TmuxSession, spawn.TmuxWindowId)] {
		if err := checker.MarkStopped(rail, db, spawn.RecordId); err != nil {
			rail.Warnf("Failed to mark Agent Attachment %s stopped: %v", spawn.RecordId, err)
		}
		return ShowResult{}, codedErr(ErrCodeAgentNotRunning, "Agent for ticket %s is not running", id)
	}
	clients, err := launcher.ListClients(tmuxPath)
	if err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to list tmux clients: %v", err)
	}
	if len(clients) > 0 {
		if err := launcher.SelectWindow(tmuxPath, spawn.TmuxSession, spawn.TmuxWindowId); err != nil {
			return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to select tmux window: %v", err)
		}
		for _, client := range clients {
			if err := launcher.SwitchClient(tmuxPath, client, spawn.TmuxSession); err != nil {
				return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to switch tmux client: %v", err)
			}
		}
		for _, client := range clients {
			if err := terminal.ActivateClient(client); err != nil {
				return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to activate terminal app: %v", err)
			}
		}
		return ShowResult{Action: ActionTmux}, nil
	}
	if err := terminal.OpenTerminal(tmuxPath, spawn.TmuxSession, spawn.TmuxWindowId); err != nil {
		return ShowResult{}, codedWrapErr(ErrCodeAgentShowFailed, err, "Failed to open Terminal: %v", err)
	}
	return ShowResult{Action: ActionTerminal}, nil
}

func ListTickets(rail miso.Rail, db *gorm.DB, p ticket.ListParam, deleted bool, checker *Checker) (ticket.ListResult, error) {
	var res ticket.ListResult
	var err error
	if deleted {
		res, err = ticket.ListDeleted(rail, db, p)
	} else {
		res, err = ticket.List(rail, db, p)
	}
	if err != nil {
		return ticket.ListResult{}, err
	}
	if checker == nil {
		return res, nil
	}
	for i := range res.Tickets {
		if res.Tickets[i].AgentAttachment != nil && res.Tickets[i].AgentSpawnId != "" {
			res.Tickets[i].AgentAttachment.Running = checker.Running(res.Tickets[i].AgentSpawnId)
		}
	}
	return res, nil
}

func GetAgentAttachment(rail miso.Rail, db *gorm.DB, ticketId string, checker *Checker) (*ticket.AgentAttachment, error) {
	id, err := requireTicketId(ticketId)
	if err != nil {
		return nil, err
	}
	if checker == nil {
		return nil, codedErr(ErrCodeAgentNotRunning, "Agent status is unavailable")
	}
	spawn, attached, err := ticket.FindAgentSpawn(rail, db, id)
	if err != nil {
		return nil, err
	}
	if !attached {
		return nil, nil
	}
	return &ticket.AgentAttachment{
		Agent:       spawn.Agent,
		TmuxSession: spawn.TmuxSession,
		TmuxWindow:  spawn.TmuxWindowName,
		Running:     checker.Running(spawn.RecordId),
	}, nil
}
