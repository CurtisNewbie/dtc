// Seam: web HTTP handlers — /edit-draft/ticket/save, /edit-draft/ticket and
// /edit-draft/ticket/discard through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

const (
	ticketEditRecord1 = "20123456789ABCDEFGHJKMNPQR0"
	ticketEditRecord2 = "20123456789ABCDEFGHJKMNPQR1"
)

func sameWebTicketEdit(a, b editdraft.TicketEditEntry) bool {
	if len(a.Images) == 0 {
		a.Images = []ticket.TicketImage{}
	}
	if len(b.Images) == 0 {
		b.Images = []ticket.TicketImage{}
	}
	return reflect.DeepEqual(a, b)
}

func sameWebNewTicketEdit(a, b editdraft.NewTicketEditEntry) bool {
	if len(a.Images) == 0 {
		a.Images = []ticket.TicketImage{}
	}
	if len(b.Images) == 0 {
		b.Images = []ticket.TicketImage{}
	}
	return reflect.DeepEqual(a, b)
}

func postTicketEditSave(t *testing.T, engine *gin.Engine, ticketId, recordId, title, home, description string, editedAt int64) miso.GnResp[editdraft.TicketEditEntry] {
	t.Helper()
	body := fmt.Sprintf(
		`{"recordId":%q,"ticketId":%q,"title":%q,"home":%q,"description":%q,"editedAt":%d}`,
		recordId, ticketId, title, home, description, editedAt,
	)
	return decodeResp[editdraft.TicketEditEntry](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", body))
}

func getTicketEdit(t *testing.T, engine *gin.Engine, ticketId string) miso.GnResp[*editdraft.TicketEditEntry] {
	t.Helper()
	return decodeResp[*editdraft.TicketEditEntry](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+ticketId, ""))
}

func TestSaveTicketEditEndpointStoresAndReturnsRow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	resp := postTicketEditSave(t, engine, created.RecordId, ticketEditRecord1, "  Edited title  ", "  portal  ", "  Edited description  ", 1730000000123)
	if resp.Error {
		t.Fatalf("save: %+v", resp)
	}
	want := editdraft.TicketEditEntry{
		RecordId:    ticketEditRecord1,
		TicketId:    created.RecordId,
		Title:       "Edited title",
		Home:        "portal",
		Description: "Edited description",
		EditedAt:    1730000000123,
	}
	if !sameWebTicketEdit(resp.Data, want) {
		t.Fatalf("save data = %+v, want %+v", resp.Data, want)
	}

	got := getTicketEdit(t, engine, created.RecordId)
	if got.Error {
		t.Fatalf("get: %+v", got)
	}
	if got.Data == nil || !sameWebTicketEdit(*got.Data, want) {
		t.Fatalf("get data = %+v, want %+v", got.Data, want)
	}
}

func TestGetTicketEditEndpointReturnsNullWithoutRow(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	resp := getTicketEdit(t, engine, created.RecordId)
	if resp.Error {
		t.Fatalf("get: %+v", resp)
	}
	if resp.Data != nil {
		t.Fatalf("get data = %+v, want nil", *resp.Data)
	}
	raw := serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+created.RecordId, "")
	if !strings.Contains(raw.Body.String(), `"data":null`) {
		t.Fatalf("response body = %s, want null data", raw.Body.String())
	}
}

func TestSaveTicketEditEndpointNewestWins(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	first := postTicketEditSave(t, engine, created.RecordId, ticketEditRecord1, "first", "h1", "d1", 200)
	if first.Error {
		t.Fatalf("first save: %+v", first)
	}
	stale := postTicketEditSave(t, engine, created.RecordId, ticketEditRecord1, "stale", "h2", "d2", 100)
	if stale.Error {
		t.Fatalf("stale save: %+v", stale)
	}
	if !sameWebTicketEdit(stale.Data, first.Data) {
		t.Fatalf("stale save data = %+v, want unchanged %+v", stale.Data, first.Data)
	}
	got := getTicketEdit(t, engine, created.RecordId)
	if got.Error || got.Data == nil || !sameWebTicketEdit(*got.Data, first.Data) {
		t.Fatalf("get after stale = %+v, %v; want %+v", got.Data, got.Error, first.Data)
	}

	newer := postTicketEditSave(t, engine, created.RecordId, ticketEditRecord1, "newer", "h3", "d3", 201)
	if newer.Error {
		t.Fatalf("newer save: %+v", newer)
	}
	if newer.Data.Title != "newer" || newer.Data.EditedAt != 201 {
		t.Fatalf("newer save data = %+v", newer.Data)
	}
}

func TestSaveTicketEditEndpointErrorCodes(t *testing.T) {
	prepare(t)
	engine := newRouter()
	draft := createTicket(t, engine, ticket.StatusDraft)
	long := strings.Repeat("x", ticket.MaxTitleLen+1)

	cases := []struct {
		name string
		body string
		want string
	}{
		{"short record id", fmt.Sprintf(`{"recordId":"abc","ticketId":%q,"title":"t","home":"h","description":"d","editedAt":1}`, draft.RecordId), ticket.ErrCodeValidationFailed},
		{"record id wrong prefix", fmt.Sprintf(`{"recordId":"30123456789ABCDEFGHJKMNPQR0","ticketId":%q,"title":"t","home":"h","description":"d","editedAt":1}`, draft.RecordId), ticket.ErrCodeValidationFailed},
		{"record id lowercase", fmt.Sprintf(`{"recordId":"20123456789abcdefghjkmnpqr0","ticketId":%q,"title":"t","home":"h","description":"d","editedAt":1}`, draft.RecordId), ticket.ErrCodeValidationFailed},
		{"record id excluded letter", fmt.Sprintf(`{"recordId":"20123456789ABCDEFGHJKMNPQRL","ticketId":%q,"title":"t","home":"h","description":"d","editedAt":1}`, draft.RecordId), ticket.ErrCodeValidationFailed},
		{"long title", fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":%q,"home":"h","description":"d","editedAt":1}`, ticketEditRecord1, draft.RecordId, long), ticket.ErrCodeValidationFailed},
		{"long home", fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"t","home":%q,"description":"d","editedAt":1}`, ticketEditRecord1, draft.RecordId, long), ticket.ErrCodeValidationFailed},
		{"unknown ticket", fmt.Sprintf(`{"recordId":%q,"ticketId":"999999","title":"t","home":"h","description":"d","editedAt":1}`, ticketEditRecord1), ticket.ErrCodeTicketNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", c.body))
			if !resp.Error || resp.ErrorCode != c.want {
				t.Fatalf("response = %+v, want %q", resp, c.want)
			}
		})
	}

	closed := createTicket(t, engine, ticket.StatusDraft)
	if resp := postStatus(t, engine, closed.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("close ticket: %+v", resp)
	}
	resp := postTicketEditSave(t, engine, closed.RecordId, ticketEditRecord1, "t", "h", "d", 1)
	if !resp.Error {
		t.Fatal("closed ticket save should fail")
	}
	if resp.ErrorCode != ticket.ErrCodeTicketReadOnly {
		t.Fatalf("closed ticket errorCode = %q, want %q", resp.ErrorCode, ticket.ErrCodeTicketReadOnly)
	}

	allowed := postTicketEditSave(t, engine, draft.RecordId, ticketEditRecord2, "  ", "  ", "d", 2)
	if allowed.Error {
		t.Fatalf("blank title/home save: %+v", allowed)
	}
	if allowed.Data.Title != "" || allowed.Data.Home != "" {
		t.Fatalf("blank title/home saved = %+v, want empties", allowed.Data)
	}
}

type ticketEditListData struct {
	Edits []editdraft.TicketEditEntry `json:"edits"`
}

func getTicketEditList(t *testing.T, engine *gin.Engine) miso.GnResp[ticketEditListData] {
	t.Helper()
	return decodeResp[ticketEditListData](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket/list", ""))
}

func TestListTicketEditsEndpointOrdersNewestFirst(t *testing.T) {
	prepare(t)
	engine := newRouter()

	empty := getTicketEditList(t, engine)
	if empty.Error {
		t.Fatalf("empty list: %+v", empty)
	}
	if empty.Data.Edits == nil || len(empty.Data.Edits) != 0 {
		t.Fatalf("empty list data = %+v, want empty edits array", empty.Data)
	}
	raw := serve(t, engine, http.MethodGet, "/edit-draft/ticket/list", "")
	if !strings.Contains(raw.Body.String(), `"edits":[]`) {
		t.Fatalf("empty list body = %s, want empty edits array", raw.Body.String())
	}

	saves := []struct {
		recordId string
		title    string
		editedAt int64
	}{
		{ticketEditRecord1, "oldest", 100},
		{ticketEditRecord2, "newest", 300},
		{"20123456789ABCDEFGHJKMNPQR2", "middle", 200},
	}
	for _, s := range saves {
		created := createTicket(t, engine, ticket.StatusDraft)
		if resp := postTicketEditSave(t, engine, created.RecordId, s.recordId, s.title, "h", "d", s.editedAt); resp.Error {
			t.Fatalf("save %s: %+v", s.title, resp)
		}
	}
	list := getTicketEditList(t, engine)
	if list.Error || list.ErrorCode != "" {
		t.Fatalf("list: %+v", list)
	}
	if len(list.Data.Edits) != 3 {
		t.Fatalf("len edits = %d, want 3 (%+v)", len(list.Data.Edits), list.Data.Edits)
	}
	want := []string{"newest", "middle", "oldest"}
	for i, title := range want {
		if list.Data.Edits[i].Title != title {
			t.Fatalf("edits[%d] = %+v, want title %q (full %+v)", i, list.Data.Edits[i], title, list.Data.Edits)
		}
	}
	if list.Data.Edits[0].RecordId != saves[1].recordId || list.Data.Edits[0].EditedAt != 300 {
		t.Fatalf("newest entry = %+v, want record %q editedAt 300", list.Data.Edits[0], saves[1].recordId)
	}
}

func TestDiscardTicketEditEndpointIsIdempotent(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	if resp := postTicketEditSave(t, engine, created.RecordId, ticketEditRecord1, "t", "h", "d", 1); resp.Error {
		t.Fatalf("save: %+v", resp)
	}
	discard := func(recordId string) miso.GnResp[EmptyRes] {
		t.Helper()
		body := fmt.Sprintf(`{"recordId":%q}`, recordId)
		return decodeResp[EmptyRes](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/discard", body))
	}
	for i, id := range []string{ticketEditRecord1, ticketEditRecord1, ticketEditRecord2} {
		resp := discard(id)
		if resp.Error {
			t.Fatalf("discard #%d (%s): %+v", i, id, resp)
		}
	}
	got := getTicketEdit(t, engine, created.RecordId)
	if got.Error || got.Data != nil {
		t.Fatalf("get after discard = %+v, %v; want nil", got.Data, got.Error)
	}
}

func TestTicketEditEndpointsKeepOneRowPerTicketAndReadUnfiltered(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	if resp := postTicketEditSave(t, engine, created.RecordId, ticketEditRecord1, "first", "h", "d", 100); resp.Error {
		t.Fatalf("first save: %+v", resp)
	}
	second := postTicketEditSave(t, engine, created.RecordId, ticketEditRecord2, "second", "h", "d", 200)
	if second.Error || second.Data.RecordId != ticketEditRecord2 {
		t.Fatalf("second save = %+v, want row %q", second, ticketEditRecord2)
	}
	if resp := postStatus(t, engine, created.RecordId, ticket.StatusClosed); resp.Error {
		t.Fatalf("close ticket: %+v", resp)
	}
	got := getTicketEdit(t, engine, created.RecordId)
	if got.Error || got.Data == nil || got.Data.RecordId != ticketEditRecord2 {
		t.Fatalf("get after close = %+v, %v; want stored row", got.Data, got.Error)
	}
}
