// Seam: ticket domain service — followed remark session parsing and fallback remark-ticket
// eligibility against a real temporary SQLite database.
package ticket

import (
	"slices"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/miso"
)

func TestRemarkSessionIdParsesSesTokenAtBoundary(t *testing.T) {
	cases := []struct {
		name   string
		remark string
		want   string
	}{
		{"bare token", "session=ses_argzqsjadxkk6zqwfgc5joz6mu", "ses_argzqsjadxkk6zqwfgc5joz6mu"},
		{"after pipe and repo", "Add background blur when a dialog is shown | repo=/Users/photon/dev/git/ticketbox session=ses_d82655277ffeuCbXFAisb1G3h2", "ses_d82655277ffeuCbXFAisb1G3h2"},
		{"trailing punctuation", "session=ses_abc, then more", "ses_abc"},
		{"multiple returns first", "session=ses_first x session=ses_second", "ses_first"},
		{"not part of a word", "notsession=ses_abc", ""},
		{"after hyphen token", "x-session=ses_abc", ""},
		{"non ses value", "session=abc", ""},
		{"empty ses value", "session=ses_", ""},
		{"absent", "no token here", ""},
		{"blank", "   ", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := RemarkSessionId(c.remark); got != c.want {
				t.Fatalf("RemarkSessionId(%q) = %q, want %q", c.remark, got, c.want)
			}
		})
	}
}

func TestRemarkAttachmentChangeEventsOnTransitionDeleteRestore(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	events, unsubscribe := SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribe)

	expectOne := func(label, id string) {
		t.Helper()
		select {
		case ids := <-events:
			if !slices.Equal(ids, []string{id}) {
				t.Fatalf("%s event ticketIds = %v, want [%s]", label, ids, id)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: no agent-attachments-changed event", label)
		}
		select {
		case ids := <-events:
			t.Fatalf("%s: duplicate event %v", label, ids)
		case <-time.After(50 * time.Millisecond):
		}
	}

	tk := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "session=ses_abc"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	expectOne("followed with session appears", tk.RecordId)

	if _, err := Transition(rail, db, tk.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition back to ready: %v", err)
	}
	expectOne("leaving followed clears fallback", tk.RecordId)

	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "session=ses_def"); err != nil {
		t.Fatalf("Transition to followed again: %v", err)
	}
	expectOne("followed with session appears again", tk.RecordId)

	if _, err := Delete(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	expectOne("delete clears fallback", tk.RecordId)

	if _, err := Restore(rail, db, tk.RecordId); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	expectOne("restore re-activates fallback", tk.RecordId)
}

func TestRemarkAttachmentChangeEventNotDuplicatedWhenStoredClearAlsoEmits(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	tk := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{tk.RecordId}, "ses_stored", "@1", "window")
	if _, err := Transition(rail, db, tk.RecordId, StatusFollowed, "session=ses_remark"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	events, unsubscribe := SubscribeAgentAttachmentChanges()
	t.Cleanup(unsubscribe)

	if _, err := Transition(rail, db, tk.RecordId, StatusDone, "done"); err != nil {
		t.Fatalf("Transition to done: %v", err)
	}
	select {
	case ids := <-events:
		if !slices.Equal(ids, []string{tk.RecordId}) {
			t.Fatalf("event ticketIds = %v, want [%s]", ids, tk.RecordId)
		}
	case <-time.After(time.Second):
		t.Fatal("no event on stored clear")
	}
	select {
	case ids := <-events:
		t.Fatalf("duplicate event on stored clear and fallback change: %v", ids)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestListRemarkAgentTicketsFiltersToFollowedWithoutStoredAttachment(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	eligible := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, eligible.RecordId, StatusFollowed, "session=ses_live_1"); err != nil {
		t.Fatalf("Transition eligible: %v", err)
	}
	plain := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, plain.RecordId, StatusFollowed, "no session token"); err != nil {
		t.Fatalf("Transition plain: %v", err)
	}
	ready := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, ready.RecordId, StatusFollowed, "session=ses_old"); err != nil {
		t.Fatalf("Transition ready: %v", err)
	}
	if _, err := Transition(rail, db, ready.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition back to ready: %v", err)
	}
	stored := seedTicket(t, db, StatusReady)
	recordAttachment(t, rail, db, []string{stored.RecordId}, "ses_stored", "@1", "window")
	if _, err := Transition(rail, db, stored.RecordId, StatusFollowed, "session=ses_remark"); err != nil {
		t.Fatalf("Transition stored: %v", err)
	}
	deleted := seedTicket(t, db, StatusReady)
	if _, err := Transition(rail, db, deleted.RecordId, StatusFollowed, "session=ses_deleted"); err != nil {
		t.Fatalf("Transition deleted: %v", err)
	}
	if _, err := Delete(rail, db, deleted.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	got, err := ListRemarkAgentTickets(rail, db)
	if err != nil {
		t.Fatalf("ListRemarkAgentTickets: %v", err)
	}
	want := []RemarkAgentTicket{{TicketId: eligible.RecordId, SessionId: "ses_live_1"}}
	if !slices.Equal(got, want) {
		t.Fatalf("remark agent tickets = %+v, want %+v", got, want)
	}

	sessionId, err := FindRemarkAgentSession(rail, db, eligible.RecordId)
	if err != nil || sessionId != "ses_live_1" {
		t.Fatalf("FindRemarkAgentSession eligible = %q, %v; want ses_live_1", sessionId, err)
	}
	for _, id := range []string{plain.RecordId, ready.RecordId, stored.RecordId, deleted.RecordId} {
		sessionId, err := FindRemarkAgentSession(rail, db, id)
		if err != nil || sessionId != "" {
			t.Fatalf("FindRemarkAgentSession(%s) = %q, %v; want empty", id, sessionId, err)
		}
	}
	if _, err := FindRemarkAgentSession(rail, db, "nosuch"); errorCode(err) != ErrCodeTicketNotFound {
		t.Fatalf("FindRemarkAgentSession unknown err = %v (code %q), want %q", err, errorCode(err), ErrCodeTicketNotFound)
	}
}
