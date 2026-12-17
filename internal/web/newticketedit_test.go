// Seam: web HTTP handlers — /edit-draft/new/save, /edit-draft/new/list and
// /edit-draft/new/discard through the miso gin router.
package web

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/editdraft"
	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

const (
	newEditRecord1 = "20123456789ABCDEFGHJKMNPQR0"
	newEditRecord2 = "20123456789ABCDEFGHJKMNPQR1"
	newEditRecord3 = "20123456789ABCDEFGHJKMNPQR2"
)

type newTicketEditListData struct {
	Edits []editdraft.NewTicketEditEntry `json:"edits"`
}

func postNewTicketEditSave(t *testing.T, engine *gin.Engine, recordId, title, home, description, status string, editedAt int64) miso.GnResp[editdraft.NewTicketEditEntry] {
	t.Helper()
	body := fmt.Sprintf(
		`{"recordId":%q,"title":%q,"home":%q,"description":%q,"status":%q,"editedAt":%d}`,
		recordId, title, home, description, status, editedAt,
	)
	return decodeResp[editdraft.NewTicketEditEntry](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", body))
}

func getNewTicketEditList(t *testing.T, engine *gin.Engine) miso.GnResp[newTicketEditListData] {
	t.Helper()
	return decodeResp[newTicketEditListData](t, serve(t, engine, http.MethodGet, "/edit-draft/new/list", ""))
}

func TestSaveNewTicketEditEndpointStoresAndReturnsRow(t *testing.T) {
	prepare(t)
	engine := newRouter()

	resp := postNewTicketEditSave(t, engine, newEditRecord1, "  New idea  ", "  ticketbox  ", "  Describe the idea  ", ticket.StatusReady, 1730000000456)
	if resp.Error {
		t.Fatalf("save: %+v", resp)
	}
	want := editdraft.NewTicketEditEntry{
		RecordId:    newEditRecord1,
		Title:       "New idea",
		Home:        "ticketbox",
		Description: "Describe the idea",
		Status:      ticket.StatusReady,
		EditedAt:    1730000000456,
	}
	if !sameWebNewTicketEdit(resp.Data, want) {
		t.Fatalf("save data = %+v, want %+v", resp.Data, want)
	}

	list := getNewTicketEditList(t, engine)
	if list.Error {
		t.Fatalf("list: %+v", list)
	}
	if len(list.Data.Edits) != 1 || !sameWebNewTicketEdit(list.Data.Edits[0], want) {
		t.Fatalf("list data = %+v, want [%+v]", list.Data.Edits, want)
	}
}

func TestSaveNewTicketEditEndpointValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	long := strings.Repeat("x", ticket.MaxTitleLen+1)
	longHome := strings.Repeat("x", ticket.MaxHomeLen+1)

	cases := []struct {
		name string
		body string
	}{
		{"short record id", fmt.Sprintf(`{"recordId":"abc","title":"t","home":"h","description":"d","status":"draft","editedAt":1}`)},
		{"record id wrong prefix", fmt.Sprintf(`{"recordId":"30123456789ABCDEFGHJKMNPQR0","title":"t","home":"h","description":"d","status":"draft","editedAt":1}`)},
		{"record id lowercase", fmt.Sprintf(`{"recordId":"20123456789abcdefghjkmnpqr0","title":"t","home":"h","description":"d","status":"draft","editedAt":1}`)},
		{"record id excluded letter", fmt.Sprintf(`{"recordId":"20123456789ABCDEFGHJKMNPQRL","title":"t","home":"h","description":"d","status":"draft","editedAt":1}`)},
		{"blank title", fmt.Sprintf(`{"recordId":%q,"title":"  ","home":"h","description":"d","status":"draft","editedAt":1}`, newEditRecord1)},
		{"long title", fmt.Sprintf(`{"recordId":%q,"title":%q,"home":"h","description":"d","status":"draft","editedAt":1}`, newEditRecord1, long)},
		{"long home", fmt.Sprintf(`{"recordId":%q,"title":"t","home":%q,"description":"d","status":"draft","editedAt":1}`, newEditRecord1, longHome)},
		{"non-creatable status", fmt.Sprintf(`{"recordId":%q,"title":"t","home":"h","description":"d","status":"followed","editedAt":1}`, newEditRecord1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := decodeResp[any](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", c.body))
			if !resp.Error || resp.ErrorCode != ticket.ErrCodeValidationFailed {
				t.Fatalf("response = %+v, want %q", resp, ticket.ErrCodeValidationFailed)
			}
		})
	}

	allowed := postNewTicketEditSave(t, engine, newEditRecord2, "title", "", "description", ticket.StatusDraft, 1)
	if allowed.Error {
		t.Fatalf("blank home save: %+v", allowed)
	}
	if allowed.Data.Home != "" {
		t.Fatalf("home = %q, want empty", allowed.Data.Home)
	}

	titleOnly := postNewTicketEditSave(t, engine, newEditRecord3, "title only", "ticketbox", "   ", ticket.StatusReady, 1)
	if titleOnly.Error {
		t.Fatalf("blank description save: %+v", titleOnly)
	}
	if titleOnly.Data.Title != "title only" || titleOnly.Data.Description != "" {
		t.Fatalf("title-only save = %+v, want title and empty description", titleOnly.Data)
	}
}

func TestSaveNewTicketEditEndpointNewestWins(t *testing.T) {
	prepare(t)
	engine := newRouter()

	first := postNewTicketEditSave(t, engine, newEditRecord1, "first", "h1", "d1", ticket.StatusDraft, 200)
	if first.Error {
		t.Fatalf("first save: %+v", first)
	}
	for _, editedAt := range []int64{100, 200} {
		stale := postNewTicketEditSave(t, engine, newEditRecord1, "stale", "h2", "d2", ticket.StatusReady, editedAt)
		if stale.Error {
			t.Fatalf("stale save %d: %+v", editedAt, stale)
		}
		if !sameWebNewTicketEdit(stale.Data, first.Data) {
			t.Fatalf("stale save %d data = %+v, want unchanged %+v", editedAt, stale.Data, first.Data)
		}
		list := getNewTicketEditList(t, engine)
		if list.Error || len(list.Data.Edits) != 1 || !sameWebNewTicketEdit(list.Data.Edits[0], first.Data) {
			t.Fatalf("list after stale save %d = %+v, %+v; want [%+v]", editedAt, list.Data, list.Error, first.Data)
		}
	}

	newer := postNewTicketEditSave(t, engine, newEditRecord1, "newer", "h3", "d3", ticket.StatusReady, 201)
	if newer.Error {
		t.Fatalf("newer save: %+v", newer)
	}
	if newer.Data.Title != "newer" || newer.Data.Home != "h3" || newer.Data.Description != "d3" ||
		newer.Data.Status != ticket.StatusReady || newer.Data.EditedAt != 201 {
		t.Fatalf("newer save data = %+v, want new fields", newer.Data)
	}
}

func TestListNewTicketEditsEndpointOrdersNewestFirst(t *testing.T) {
	prepare(t)
	engine := newRouter()

	saves := []struct {
		recordId string
		title    string
		editedAt int64
	}{
		{newEditRecord1, "oldest", 100},
		{newEditRecord2, "newest", 300},
		{newEditRecord3, "middle", 200},
	}
	for _, s := range saves {
		if resp := postNewTicketEditSave(t, engine, s.recordId, s.title, "h", "d", ticket.StatusDraft, s.editedAt); resp.Error {
			t.Fatalf("save %s: %+v", s.title, resp)
		}
	}
	list := getNewTicketEditList(t, engine)
	if list.Error {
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
}

func TestDiscardNewTicketEditEndpointIsIdempotent(t *testing.T) {
	prepare(t)
	engine := newRouter()

	if resp := postNewTicketEditSave(t, engine, newEditRecord1, "t", "h", "d", ticket.StatusDraft, 1); resp.Error {
		t.Fatalf("save: %+v", resp)
	}
	discard := func(recordId string) miso.GnResp[EmptyRes] {
		t.Helper()
		body := fmt.Sprintf(`{"recordId":%q}`, recordId)
		return decodeResp[EmptyRes](t, serve(t, engine, http.MethodPost, "/edit-draft/new/discard", body))
	}
	for i, id := range []string{newEditRecord1, newEditRecord1, newEditRecord2} {
		resp := discard(id)
		if resp.Error {
			t.Fatalf("discard #%d (%s): %+v", i, id, resp)
		}
	}
	list := getNewTicketEditList(t, engine)
	if list.Error || len(list.Data.Edits) != 0 {
		t.Fatalf("list after discard = %+v, %+v; want empty", list.Data, list.Error)
	}
	raw := serve(t, engine, http.MethodGet, "/edit-draft/new/list", "")
	if !strings.Contains(raw.Body.String(), `"edits":[]`) {
		t.Fatalf("list body = %s, want empty edits array", raw.Body.String())
	}
}
