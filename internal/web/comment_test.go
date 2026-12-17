// Seam: web HTTP handlers — /ticket/comment and /ticket/comments through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

func postComment(t *testing.T, engine *gin.Engine, id, content string) miso.GnResp[ticket.Comment] {
	t.Helper()
	body := fmt.Sprintf(`{"id":%q,"content":%q}`, id, content)
	return decodeResp[ticket.Comment](t, serve(t, engine, http.MethodPost, "/ticket/comment", body))
}

func TestCommentEndpointAppendsAndReturnsCreatedComment(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)

	resp := postComment(t, engine, created.RecordId, "  agent note  ")
	if resp.Error {
		t.Fatalf("comment: %+v", resp)
	}
	if resp.Data.Content != "agent note" {
		t.Fatalf("content = %q, want trimmed %q", resp.Data.Content, "agent note")
	}
	if resp.Data.Time.IsZero() {
		t.Fatal("comment time is zero, want server time")
	}
}

type commentsRespData struct {
	Comments []ticket.Comment `json:"comments"`
}

func getComments(t *testing.T, engine *gin.Engine, id string) miso.GnResp[commentsRespData] {
	t.Helper()
	return decodeResp[commentsRespData](t, serve(t, engine, http.MethodGet, "/ticket/comments?id="+id, ""))
}

func TestListCommentsEndpointReturnsNewestFirstAndEmptyArray(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	empty := getComments(t, engine, created.RecordId)
	if empty.Error {
		t.Fatalf("comments: %+v", empty)
	}
	if empty.Data.Comments == nil || len(empty.Data.Comments) != 0 {
		t.Fatalf("empty comments = %+v, want empty array", empty.Data.Comments)
	}
	raw := serve(t, engine, http.MethodGet, "/ticket/comments?id="+created.RecordId, "")
	if !strings.Contains(raw.Body.String(), `"comments":[]`) {
		t.Fatalf("empty comments body = %s, want empty array", raw.Body.String())
	}

	for _, content := range []string{"first", "second"} {
		if resp := postComment(t, engine, created.RecordId, content); resp.Error {
			t.Fatalf("post comment %q: %+v", content, resp)
		}
	}
	got := getComments(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments: %+v", got)
	}
	want := []string{"second", "first"}
	if len(got.Data.Comments) != len(want) {
		t.Fatalf("comments = %+v, want %v", got.Data.Comments, want)
	}
	for i, content := range want {
		if got.Data.Comments[i].Content != content {
			t.Fatalf("comments[%d] = %q, want %q (newest first)", i, got.Data.Comments[i].Content, content)
		}
		if got.Data.Comments[i].Time.IsZero() {
			t.Fatalf("comments[%d] time is zero", i)
		}
	}
}

func TestCommentEndpointErrorCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	live := createTicket(t, engine, ticket.StatusReady)

	if resp := postComment(t, engine, "999999", "   "); resp.ErrorCode != ticket.ErrCodeValidationFailed {
		t.Fatalf("blank content on unknown id errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeValidationFailed)
	}
	if resp := postComment(t, engine, "999999", "note"); resp.ErrorCode != ticket.ErrCodeTicketNotFound {
		t.Fatalf("unknown id errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketNotFound)
	}

	deleted := createTicket(t, engine, ticket.StatusDraft)
	if resp := postID(t, engine, "/ticket/delete", deleted.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}
	if resp := postComment(t, engine, deleted.RecordId, "note"); resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("deleted ticket errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}

	if resp := postComment(t, engine, live.RecordId, "  ok  "); resp.Error {
		t.Fatalf("live comment: %+v", resp)
	}
}

func TestListCommentsEndpointAllowsDeletedAndRejectsMissingOrUnknownId(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusReady)
	if resp := postComment(t, engine, created.RecordId, "before delete"); resp.Error {
		t.Fatalf("comment: %+v", resp)
	}
	if resp := postID(t, engine, "/ticket/delete", created.RecordId); resp.Error {
		t.Fatalf("delete: %+v", resp)
	}

	got := getComments(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("comments for deleted ticket: %+v", got)
	}
	if len(got.Data.Comments) != 1 || got.Data.Comments[0].Content != "before delete" {
		t.Fatalf("comments = %+v, want comment before delete", got.Data.Comments)
	}

	for _, query := range []string{"?id=999999", "?id=", ""} {
		t.Run("query "+query, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodGet, "/ticket/comments"+query, ""))
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeTicketNotFound {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeTicketNotFound)
			}
		})
	}
}

func TestTicketEntryResponsesOmitCommentsAndSearchIgnoresThem(t *testing.T) {
	prepare(t)
	engine := newRouter()

	checkEntry := func(name, method, path, body string) {
		t.Helper()
		rec := serve(t, engine, method, path, body)
		resp := decodeResp[any](t, rec)
		if resp.Error {
			t.Fatalf("%s: %+v", name, resp)
		}
		if strings.Contains(rec.Body.String(), `"comments"`) {
			t.Fatalf("%s body = %s, want no comments field", name, rec.Body.String())
		}
	}

	createRec := serve(t, engine, http.MethodPost, "/ticket/create", `{"title":"Alpha","home":"ticketbox","description":"d","status":"draft"}`)
	createResp := decodeResp[ticket.Entry](t, createRec)
	if createResp.Error {
		t.Fatalf("create: %+v", createResp)
	}
	if strings.Contains(createRec.Body.String(), `"comments"`) {
		t.Fatalf("create body = %s, want no comments field", createRec.Body.String())
	}
	id := createResp.Data.RecordId
	if resp := postComment(t, engine, id, "uniquecommentword"); resp.Error {
		t.Fatalf("comment: %+v", resp)
	}

	checkEntry("list", http.MethodGet, "/ticket/list", "")
	checkEntry("update", http.MethodPost, "/ticket/update", fmt.Sprintf(`{"id":%q,"title":"Beta","home":"ticketbox","description":"d"}`, id))
	checkEntry("status", http.MethodPost, "/ticket/status", fmt.Sprintf(`{"id":%q,"status":"ready","remark":""}`, id))
	checkEntry("delete", http.MethodPost, "/ticket/delete", fmt.Sprintf(`{"id":%q}`, id))
	checkEntry("deleted list", http.MethodGet, "/ticket/deleted", "")
	checkEntry("restore", http.MethodPost, "/ticket/restore", fmt.Sprintf(`{"id":%q}`, id))

	search := decodeResp[ListTicketRes](t, serve(t, engine, http.MethodGet, "/ticket/list?q=uniquecommentword", ""))
	if search.Error {
		t.Fatalf("search: %+v", search)
	}
	if search.Data.Total != 0 || len(search.Data.Tickets) != 0 {
		t.Fatalf("search matched comment content = %+v, want none", search.Data)
	}
}
