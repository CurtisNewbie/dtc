// Seam: web HTTP handlers — unread Comment list projection, mark-read endpoint and its SSE signal,
// and fixed query count for the ticket list over the miso gin router.
package web

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type markCommentsReadRespData struct {
	RecordId           string `json:"id"`
	UnreadCommentCount int    `json:"unreadCommentCount"`
}

func postCommentRead(t *testing.T, engine *gin.Engine, id string) miso.GnResp[markCommentsReadRespData] {
	t.Helper()
	return decodeResp[markCommentsReadRespData](t, serve(t, engine, http.MethodPost, "/ticket/comments/read", fmt.Sprintf(`{"id":%q}`, id)))
}

func TestTicketListIncludesUnreadCommentCountAndMarkReadEndpointResetsIt(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)

	raw := serve(t, engine, http.MethodGet, "/ticket/list", "")
	if !strings.Contains(raw.Body.String(), `"unreadCommentCount":0`) {
		t.Fatalf("list body = %s, want unreadCommentCount 0", raw.Body.String())
	}
	for _, content := range []string{"first", "second"} {
		if resp := postComment(t, engine, created.RecordId, content); resp.Error {
			t.Fatalf("comment: %+v", resp)
		}
	}
	entry := listTicket(t, engine, created.RecordId)
	if entry.UnreadCommentCount != 2 {
		t.Fatalf("listed unreadCommentCount = %d, want 2", entry.UnreadCommentCount)
	}
	raw = serve(t, engine, http.MethodGet, "/ticket/list", "")
	if !strings.Contains(raw.Body.String(), `"unreadCommentCount":2`) {
		t.Fatalf("list body = %s, want unreadCommentCount 2", raw.Body.String())
	}

	resp := postCommentRead(t, engine, created.RecordId)
	if resp.Error {
		t.Fatalf("mark read: %+v", resp)
	}
	if resp.Data.RecordId != created.RecordId || resp.Data.UnreadCommentCount != 0 {
		t.Fatalf("mark read response = %+v, want id %q and 0 unread", resp.Data, created.RecordId)
	}
	if got := listTicket(t, engine, created.RecordId).UnreadCommentCount; got != 0 {
		t.Fatalf("listed unreadCommentCount after mark read = %d, want 0", got)
	}
	repeat := postCommentRead(t, engine, created.RecordId)
	if repeat.Error || repeat.Data.UnreadCommentCount != 0 {
		t.Fatalf("repeat mark read response = %+v, want 0 unread", repeat)
	}
}

func TestMarkCommentsReadEndpointAllowsDoneAndClosedAndRejectsDeleted(t *testing.T) {
	prepare(t)
	engine := newRouter()

	done := createTicket(t, engine, ticket.StatusReady)
	if resp := postStatus(t, engine, done.RecordId, ticket.StatusFollowed); resp.Error {
		t.Fatalf("ready to followed: %+v", resp)
	}
	if resp := postStatus(t, engine, done.RecordId, ticket.StatusDone); resp.Error {
		t.Fatalf("followed to done: %+v", resp)
	}
	closed := createTicket(t, engine, ticket.StatusDraft)
	if resp := postStatus(t, engine, closed.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("draft to closed: %+v", resp)
	}
	for _, id := range []string{done.RecordId, closed.RecordId} {
		if resp := postComment(t, engine, id, "note"); resp.Error {
			t.Fatalf("comment: %+v", resp)
		}
		if resp := postCommentRead(t, engine, id); resp.Error {
			t.Fatalf("mark read on non-deleted ticket: %+v", resp)
		}
		if got := listTicket(t, engine, id).UnreadCommentCount; got != 0 {
			t.Fatalf("unreadCommentCount after mark read = %d, want 0", got)
		}
	}

	deleted := createTicket(t, engine, ticket.StatusDraft)
	if resp := postComment(t, engine, deleted.RecordId, "note"); resp.Error {
		t.Fatalf("comment: %+v", resp)
	}
	if resp := postID(t, engine, "/ticket/delete", deleted.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	if resp := postCommentRead(t, engine, deleted.RecordId); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("deleted mark read response = %+v, want %s", resp, ticket.ErrCodeTicketReadOnly)
	}
	if resp := postCommentRead(t, engine, "  "); !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank id response = %+v, want %s", resp, ticket.ErrCodeValidationFailed)
	}
	if resp := postCommentRead(t, engine, "999999"); !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown id response = %+v, want %s", resp, ticket.ErrCodeTicketNotFound)
	}
}

func TestTicketEventsDeliversOnMarkCommentsReadOnlyWhenSuccessful(t *testing.T) {
	prepare(t)
	srv := newTicketServer(t)

	seeded := createTicketViaHTTP(t, srv.URL, ticket.StatusReady)
	postExpectOK(t, srv.URL, "/ticket/comment", fmt.Sprintf(`{"id":%q,"content":"note"}`, seeded.RecordId))
	sub := openTicketEvents(t, srv.URL)
	postExpectError(t, srv.URL, "/ticket/comments/read", `{"id":"424242"}`)
	assertNoTicketEvent(t, sub, 100*time.Millisecond)

	postExpectOK(t, srv.URL, "/ticket/comments/read", fmt.Sprintf(`{"id":%q}`, seeded.RecordId))
	expectTicketsChanged(t, sub)
}

type countingLogger struct {
	logger.Interface
	mu     sync.Mutex
	traces int
}

func (l *countingLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	l.mu.Lock()
	l.traces++
	l.mu.Unlock()
}

func (l *countingLogger) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.traces
}

func countListQueries(t *testing.T, db *gorm.DB, engine *gin.Engine) (int, ListTicketRes) {
	t.Helper()
	prev := db.Logger
	counter := &countingLogger{Interface: prev}
	db.Logger = counter
	defer func() { db.Logger = prev }()
	resp := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list?size=200", ""))
	if resp.Error {
		t.Fatalf("list: %+v", resp)
	}
	return counter.count(), resp.Data
}

func TestTicketListUnreadCountsUseFixedQueryCount(t *testing.T) {
	db := prepare(t)
	engine := newRouter()

	seed := func(n int) {
		for i := 0; i < n; i++ {
			tk := createTicket(t, engine, ticket.StatusReady)
			if resp := postComment(t, engine, tk.RecordId, "note"); resp.Error {
				t.Fatalf("comment: %+v", resp)
			}
		}
	}
	seed(1)
	smallQueries, smallList := countListQueries(t, db, engine)
	seed(12)
	largeQueries, largeList := countListQueries(t, db, engine)

	if smallQueries != largeQueries {
		t.Fatalf("list queries with %d tickets = %d, with %d tickets = %d, want fixed query count",
			len(smallList.Tickets), smallQueries, len(largeList.Tickets), largeQueries)
	}
	if largeQueries < 3 || largeQueries > 4 {
		t.Fatalf("list queries = %d, want between 3 and 4", largeQueries)
	}
	for _, entry := range largeList.Tickets {
		if entry.UnreadCommentCount != 1 {
			t.Fatalf("ticket %s unreadCommentCount = %d, want 1", entry.RecordId, entry.UnreadCommentCount)
		}
	}
}
