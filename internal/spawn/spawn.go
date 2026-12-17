package spawn

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/homeoption"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	AgentOpencode = "opencode"

	SessionIdPrefix = "ses_"

	EnvOpencode  = "TICKETBOX_OPENCODE"
	EnvSessionId = "TICKETBOX_SESSION_ID"
	EnvPrompt    = "TICKETBOX_PROMPT"
)

const (
	WindowCommand = `exec "$TICKETBOX_OPENCODE" --session "$TICKETBOX_SESSION_ID" --prompt "$TICKETBOX_PROMPT"`
)

const (
	ErrCodeValidationFailed    = "VALIDATION_FAILED"
	ErrCodeAgentUnsupported    = "SPAWN_AGENT_UNSUPPORTED"
	ErrCodeTicketNotFound      = "TICKET_NOT_FOUND"
	ErrCodeTicketNotReady      = "TICKET_NOT_READY"
	ErrCodeHomeNotFound        = "SPAWN_HOME_NOT_FOUND"
	ErrCodePathMissing         = "SPAWN_PATH_MISSING"
	ErrCodePathInvalid         = "SPAWN_PATH_INVALID"
	ErrCodeTmuxUnavailable     = "SPAWN_TMUX_UNAVAILABLE"
	ErrCodeOpencodeUnavailable = "SPAWN_OPENCODE_UNAVAILABLE"
	ErrCodeNoTmuxSession       = "SPAWN_NO_TMUX_SESSION"
	ErrCodeFailed              = "SPAWN_FAILED"
)

type Param struct {
	TicketId string
	Agent    string
}

type Result struct {
	TicketId    string `json:"ticketId"`
	Agent       string `json:"agent"`
	SessionId   string `json:"sessionId"`
	TmuxSession string `json:"tmuxSession"`
	WindowName  string `json:"windowName"`
}

type Session struct {
	Name         string
	Activity     int64
	LastAttached int64
	Created      int64
}

type WindowRequest struct {
	TmuxBinary string
	Session    string
	WindowName string
	WorkDir    string
	Env        []string
	Command    string
}

type Launcher interface {
	ResolveBinary(tool string) (string, error)
	ListSessions(tmuxPath string) ([]Session, error)
	NewWindow(req WindowRequest) error
}

var ErrToolUnavailable = errs.NewErrfCode("SPAWN_TOOL_UNAVAILABLE", "tool unavailable")

func Spawn(rail miso.Rail, db *gorm.DB, p Param, launcher Launcher) (Result, error) {
	ticketId := strings.TrimSpace(p.TicketId)
	if ticketId == "" {
		return Result{}, codedErr(ErrCodeValidationFailed, "Ticket id is required")
	}
	agent := strings.TrimSpace(p.Agent)
	if agent == "" {
		return Result{}, codedErr(ErrCodeValidationFailed, "Agent is required")
	}
	if agent != AgentOpencode {
		return Result{}, codedErr(ErrCodeAgentUnsupported, "Unsupported agent %q", agent)
	}

	var t ticket.Ticket
	n, err := dbquery.NewQuery(rail, db).Table(ticket.TableTicket).Eq("record_id", ticketId).Scan(&t)
	if err != nil {
		return Result{}, codedWrapErr(ErrCodeFailed, err, "Failed to load ticket %s", ticketId)
	}
	if n < 1 {
		return Result{}, codedErr(ErrCodeTicketNotFound, "Ticket %s not found", ticketId)
	}
	if t.Deleted {
		return Result{}, codedErr(ErrCodeTicketNotReady, "Ticket %s is deleted", ticketId)
	}
	if t.Status != ticket.StatusReady {
		return Result{}, codedErr(ErrCodeTicketNotReady, "Ticket %s is not ready", ticketId)
	}

	opt, found, err := homeoption.FindActiveByName(rail, db, t.Home)
	if err != nil {
		return Result{}, codedWrapErr(ErrCodeFailed, err, "Failed to load Home Option for %q", t.Home)
	}
	if !found {
		return Result{}, codedErr(ErrCodeHomeNotFound, "No active Home Option matches Home %q", t.Home)
	}

	workDir := strings.TrimSpace(opt.AbsolutePath)
	if workDir == "" {
		return Result{}, codedErr(ErrCodePathMissing, "Home Option %q has no absolute path", opt.Name)
	}
	if !filepath.IsAbs(workDir) {
		return Result{}, codedErr(ErrCodePathInvalid, "Home Option path %q is not absolute", workDir)
	}
	info, err := os.Stat(workDir)
	if err != nil {
		return Result{}, codedWrapErr(ErrCodePathInvalid, err, "Home Option path %q is invalid: %v", workDir, err)
	}
	if !info.IsDir() {
		return Result{}, codedErr(ErrCodePathInvalid, "Home Option path %q is not a directory", workDir)
	}

	tmuxPath, err := launcher.ResolveBinary("tmux")
	if err != nil {
		return Result{}, codedWrapErr(ErrCodeTmuxUnavailable, err, "tmux is unavailable: %v", err)
	}
	opencodePath, err := launcher.ResolveBinary(AgentOpencode)
	if err != nil {
		return Result{}, codedWrapErr(ErrCodeOpencodeUnavailable, err, "opencode is unavailable: %v", err)
	}
	sessions, err := launcher.ListSessions(tmuxPath)
	if err != nil {
		if errors.Is(err, ErrToolUnavailable) {
			return Result{}, codedWrapErr(ErrCodeTmuxUnavailable, err, "tmux could not be executed: %v", err)
		}
		return Result{}, codedWrapErr(ErrCodeNoTmuxSession, err, "No tmux session is available: %v", err)
	}
	if len(sessions) == 0 {
		return Result{}, codedErr(ErrCodeNoTmuxSession, "No tmux session is available")
	}
	session := sessions[0]
	for _, s := range sessions[1:] {
		if newerSession(s, session) {
			session = s
		}
	}

	sessionId, err := newSessionId()
	if err != nil {
		return Result{}, err
	}
	prompt := buildPrompt(t.RecordId, opt.ExtraPrompt)
	windowName := opt.Name + "-" + shortId(t.RecordId)
	if err := launcher.NewWindow(WindowRequest{
		TmuxBinary: tmuxPath,
		Session:    session.Name,
		WindowName: windowName,
		WorkDir:    workDir,
		Env: []string{
			EnvOpencode + "=" + opencodePath,
			EnvSessionId + "=" + sessionId,
			EnvPrompt + "=" + prompt,
		},
		Command: WindowCommand,
	}); err != nil {
		return Result{}, codedWrapErr(ErrCodeFailed, err, "Failed to create tmux window: %v", err)
	}
	return Result{
		TicketId:    t.RecordId,
		Agent:       AgentOpencode,
		SessionId:   sessionId,
		TmuxSession: session.Name,
		WindowName:  windowName,
	}, nil
}

func newSessionId() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", codedWrapErr(ErrCodeFailed, err, "Failed to generate session id: %v", err)
	}
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	return SessionIdPrefix + strings.ToLower(encoded), nil
}

func buildPrompt(ticketId string, extraPrompt string) string {
	lines := []string{
		"Load ticketbox skill, work on ticket " + ticketId,
		`Update the ticket as "followed" with remark.`,
	}
	if extra := strings.TrimSpace(extraPrompt); extra != "" {
		lines = append(lines, extra)
	}
	lines = append(lines, "Once you are done, set the ticket from ticketbox as done with remark.")
	return strings.Join(lines, "\n")
}

func shortId(ticketId string) string {
	if len(ticketId) > 8 {
		return ticketId[len(ticketId)-8:]
	}
	return ticketId
}

func newerSession(a, b Session) bool {
	if a.Activity != b.Activity {
		return a.Activity > b.Activity
	}
	if a.LastAttached != b.LastAttached {
		return a.LastAttached > b.LastAttached
	}
	if a.Created != b.Created {
		return a.Created > b.Created
	}
	return a.Name > b.Name
}

func codedErr(code string, msg string, args ...any) error {
	return errs.NewErrfCode(code, msg, args...)
}

func codedWrapErr(code string, cause error, msg string, args ...any) error {
	return errs.WrapErrfCode(cause, code, msg, args...)
}
