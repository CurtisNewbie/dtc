// Seam: web HTTP handlers — followed remark fallback Agent Attachment list/attachment/show
// projections and SSE change on followed remark transition over the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
)

func TestTicketAttachmentEndpointsExposeFollowedRemarkFallback(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)

	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	if resp := postStatusRemark(t, engine, tk.RecordId, ticket.StatusFollowed, "took it session=ses_web"); resp.Error {
		t.Fatalf("followed with remark: %+v", resp)
	}
	findAttachment := func() *ticket.AgentAttachment {
		t.Helper()
		list := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list", ""))
		if list.Error {
			t.Fatalf("list: %+v", list)
		}
		for _, entry := range list.Data.Tickets {
			if entry.RecordId == tk.RecordId {
				return entry.AgentAttachment
			}
		}
		t.Fatalf("ticket %s not in list", tk.RecordId)
		return nil
	}

	got := findAttachment()
	if got == nil || got.Agent != spawn.AgentOpencode || got.Running || got.TmuxSession != "" || got.TmuxWindow != "" {
		t.Fatalf("list attachment before checker = %+v, want opencode running false", got)
	}
	attResp := decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, ""))
	if attResp.Error || attResp.Data.AgentAttachment == nil || attResp.Data.AgentAttachment.Agent != spawn.AgentOpencode || attResp.Data.AgentAttachment.Running {
		t.Fatalf("attachment before checker = %+v, want opencode running false", attResp)
	}

	show := decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/show", fmt.Sprintf(`{"id":%q}`, tk.RecordId)))
	if !show.Error || show.ErrorCode != spawn.ErrCodeAgentNotRunning {
		t.Fatalf("show before running = %+v, want %s", show, spawn.ErrCodeAgentNotRunning)
	}

	launcher.agentWindows = []spawn.AgentWindow{{
		Session: "dev", WindowId: "@9", WindowName: "remark-web",
		Panes: []spawn.AgentPane{{Pid: 2000, Tty: "/dev/ttys070"}},
	}}
	launcher.processes = []spawn.AgentProcess{{
		Pid: 2001, Ppid: 2000, Tty: "ttys070", Args: "opencode --session ses_web",
	}}
	if err := spawnChecker.Check(miso.EmptyRail(), testDB, launcher); err != nil {
		t.Fatalf("checker check: %v", err)
	}

	got = findAttachment()
	if got == nil || !got.Running || got.Agent != spawn.AgentOpencode || got.TmuxSession != "dev" || got.TmuxWindow != "remark-web" {
		t.Fatalf("list attachment live = %+v, want running dev/remark-web", got)
	}
	attResp = decodeResp[ticketAttachmentData](t, serve(t, engine, http.MethodGet, "/ticket/attachment?id="+tk.RecordId, ""))
	if attResp.Error || attResp.Data.AgentAttachment == nil || !attResp.Data.AgentAttachment.Running ||
		attResp.Data.AgentAttachment.TmuxSession != "dev" || attResp.Data.AgentAttachment.TmuxWindow != "remark-web" {
		t.Fatalf("attachment live = %+v, want running dev/remark-web", attResp)
	}

	launcher.clients = []string{"/dev/ttys001"}
	show = decodeResp[spawn.ShowResult](t, serve(t, engine, http.MethodPost, "/ticket/agent/show", fmt.Sprintf(`{"id":%q}`, tk.RecordId)))
	if show.Error || show.Data.Action != spawn.ActionTmux {
		t.Fatalf("show live = %+v, want action tmux", show)
	}
	if !slices.Equal(launcher.selectCalls, []string{launcher.tmuxPath, "dev", "@9"}) {
		t.Fatalf("select calls = %v, want fallback tmux target", launcher.selectCalls)
	}
}

func TestTicketEventsEmitsAgentAttachmentsChangedOnFollowedRemarkTransition(t *testing.T) {
	prepare(t)
	engine := newRouter()
	launcher := newFakeLauncher()
	terminal := &fakeTerminal{}
	withSpawnAgentRig(t, launcher, terminal)
	tk := createSpawnTicket(t, engine, "ticketbox", ticket.StatusReady)
	srv := newTicketServer(t)

	sub := openTicketEvents(t, srv.URL)
	postExpectOK(t, srv.URL, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"followed","remark":%q}`, tk.RecordId, "session=ses_web"))
	expectAgentAttachmentsChanged(t, sub, []string{tk.RecordId})
}
