// Seam: web HTTP handlers — unsaved edit image persistence, validation and discard
// release through the miso gin router.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

type unsavedEditImageEntryResp struct {
	RecordId    string          `json:"recordId"`
	TicketId    string          `json:"ticketId"`
	Title       string          `json:"title"`
	Home        string          `json:"home"`
	Description string          `json:"description"`
	Status      string          `json:"status"`
	EditedAt    int64           `json:"editedAt"`
	Images      []imageMetaResp `json:"images"`
}

func postTicketEditSaveWithImages(t *testing.T, engine *gin.Engine, ticketId, recordId, title string, imageIds []string, editedAt int64) miso.GnResp[unsavedEditImageEntryResp] {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"recordId":    recordId,
		"ticketId":    ticketId,
		"title":       title,
		"home":        "ticketbox",
		"description": "desc",
		"editedAt":    editedAt,
		"imageIds":    imageIds,
	})
	if err != nil {
		t.Fatalf("marshal ticket edit body: %v", err)
	}
	return decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", string(body)))
}

func postNewTicketEditSaveWithImages(t *testing.T, engine *gin.Engine, recordId, title string, imageIds []string, editedAt int64) miso.GnResp[unsavedEditImageEntryResp] {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"recordId":    recordId,
		"title":       title,
		"home":        "ticketbox",
		"description": "desc",
		"status":      ticket.StatusDraft,
		"editedAt":    editedAt,
		"imageIds":    imageIds,
	})
	if err != nil {
		t.Fatalf("marshal new ticket edit body: %v", err)
	}
	return decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", string(body)))
}

func TestTicketUnsavedEditPersistsOrderedImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	attached := uploadTestImage(t, engine, "attached.png", testPNG())
	unbound := uploadTestImage(t, engine, "unbound.png", testPNG())
	created := createTicketWithImages(t, engine, "draft", []string{attached.Id})
	if created.Error {
		t.Fatalf("create ticket: %+v", created)
	}

	saved := postTicketEditSaveWithImages(t, engine, created.Data.Id, ticketEditRecord1, "Edited", []string{unbound.Id, attached.Id}, 100)
	if saved.Error {
		t.Fatalf("save unsaved edit: %+v", saved)
	}
	requireImagesEqual(t, "save response", saved.Data.Images, []imageMetaResp{unbound, attached})

	marshal, err := json.Marshal(saved.Data)
	if err != nil || len(marshal) == 0 {
		t.Fatalf("marshal response: %v", err)
	}
	if !jsonHasKey(marshal, "images") {
		t.Fatalf("save response %s lacks images field", marshal)
	}

	got := decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+created.Data.Id, ""))
	if got.Error {
		t.Fatalf("get unsaved edit: %+v", got)
	}
	requireImagesEqual(t, "get response", got.Data.Images, []imageMetaResp{unbound, attached})

	list := decodeResp[struct {
		Edits []unsavedEditImageEntryResp `json:"edits"`
	}](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket/list", ""))
	if list.Error || len(list.Data.Edits) != 1 {
		t.Fatalf("list unsaved edits: %+v", list)
	}
	requireImagesEqual(t, "list response", list.Data.Edits[0].Images, []imageMetaResp{unbound, attached})
}

func TestNewTicketUnsavedEditPersistsOrderedImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	first := uploadTestImage(t, engine, "first.png", testPNG())
	second := uploadTestImage(t, engine, "second.png", testPNG())

	saved := postNewTicketEditSaveWithImages(t, engine, newEditRecord1, "New idea", []string{second.Id, first.Id}, 100)
	if saved.Error {
		t.Fatalf("save unsaved edit: %+v", saved)
	}
	requireImagesEqual(t, "save response", saved.Data.Images, []imageMetaResp{second, first})

	list := decodeResp[struct {
		Edits []unsavedEditImageEntryResp `json:"edits"`
	}](t, serve(t, engine, http.MethodGet, "/edit-draft/new/list", ""))
	if list.Error || len(list.Data.Edits) != 1 {
		t.Fatalf("list unsaved edits: %+v", list)
	}
	requireImagesEqual(t, "list response", list.Data.Edits[0].Images, []imageMetaResp{second, first})
}

func TestNewTicketUnsavedEditAllowsImageOnlyPayload(t *testing.T) {
	prepare(t)
	engine := newRouter()
	img := uploadTestImage(t, engine, "only.png", testPNG())

	body := fmt.Sprintf(`{"recordId":%q,"title":"","home":"","description":"","status":%q,"editedAt":1,"imageIds":[%q]}`,
		newEditRecord1, ticket.StatusDraft, img.Id)
	saved := decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save", body))
	if saved.Error {
		t.Fatalf("save image-only unsaved edit: %+v", saved)
	}
	requireImagesEqual(t, "save response", saved.Data.Images, []imageMetaResp{img})

	list := decodeResp[struct {
		Edits []unsavedEditImageEntryResp `json:"edits"`
	}](t, serve(t, engine, http.MethodGet, "/edit-draft/new/list", ""))
	if list.Error || len(list.Data.Edits) != 1 {
		t.Fatalf("list unsaved edits: %+v", list)
	}
	requireImagesEqual(t, "list response", list.Data.Edits[0].Images, []imageMetaResp{img})

	noImages := decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodPost, "/edit-draft/new/save",
		fmt.Sprintf(`{"recordId":"20123456789ABCDEFGHJKMNPQR1","title":"","home":"","description":"","status":%q,"editedAt":2}`, ticket.StatusDraft)))
	if !noImages.Error || noImages.ErrorCode != "VALIDATION_FAILED" {
		t.Fatalf("save no-image unsaved edit with empty fields = %+v, want VALIDATION_FAILED", noImages)
	}
}

func TestNewTicketEditEndpointStaleSaveIgnoresInvalidImageIds(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	kept := uploadTestImage(t, engine, "kept.png", testPNG())
	vanished := uploadTestImage(t, engine, "vanished.png", testPNG())
	if err := db.Exec("DELETE FROM "+ticket.TableTicketImage+" WHERE record_id = ?", vanished.Id).Error; err != nil {
		t.Fatalf("delete vanished image row: %v", err)
	}

	first := postNewTicketEditSaveWithImages(t, engine, newEditRecord1, "first", []string{kept.Id}, 200)
	if first.Error {
		t.Fatalf("first save: %+v", first)
	}
	for _, ids := range [][]string{
		{"20123456789ABCDEFGHJKMNPQR1"},
		{vanished.Id},
		{kept.Id, kept.Id},
		{"  "},
	} {
		stale := postNewTicketEditSaveWithImages(t, engine, newEditRecord1, "stale", ids, 100)
		if stale.Error {
			t.Fatalf("stale save with imageIds %v: %+v", ids, stale)
		}
	}
	list := decodeResp[struct {
		Edits []unsavedEditImageEntryResp `json:"edits"`
	}](t, serve(t, engine, http.MethodGet, "/edit-draft/new/list", ""))
	if list.Error || len(list.Data.Edits) != 1 {
		t.Fatalf("list after stale saves: %+v", list)
	}
	requireImagesEqual(t, "stored after stale saves", list.Data.Edits[0].Images, []imageMetaResp{kept})
}

func TestTicketEditEndpointStaleSaveIgnoresInvalidImageIds(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	kept := uploadTestImage(t, engine, "kept.png", testPNG())
	vanished := uploadTestImage(t, engine, "vanished.png", testPNG())
	if err := db.Exec("DELETE FROM "+ticket.TableTicketImage+" WHERE record_id = ?", vanished.Id).Error; err != nil {
		t.Fatalf("delete vanished image row: %v", err)
	}
	created := createTicket(t, engine, ticket.StatusDraft)

	first := postTicketEditSaveWithImages(t, engine, created.RecordId, ticketEditRecord1, "first", []string{kept.Id}, 200)
	if first.Error {
		t.Fatalf("first save: %+v", first)
	}
	cases := []struct {
		recordId string
		ids      []string
	}{
		{ticketEditRecord1, []string{"20123456789ABCDEFGHJKMNPQR1"}},
		{ticketEditRecord1, []string{vanished.Id}},
		{ticketEditRecord1, []string{kept.Id, kept.Id}},
		{ticketEditRecord1, []string{"  "}},
		{ticketEditRecord2, []string{"20123456789ABCDEFGHJKMNPQR1"}},
	}
	for _, c := range cases {
		stale := postTicketEditSaveWithImages(t, engine, created.RecordId, c.recordId, "stale", c.ids, 100)
		if stale.Error {
			t.Fatalf("stale save with imageIds %v: %+v", c.ids, stale)
		}
	}
	got := decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+created.RecordId, ""))
	if got.Error || got.Data.RecordId != ticketEditRecord1 {
		t.Fatalf("get after stale saves: %+v, %v", got.Data, got.Error)
	}
	requireImagesEqual(t, "stored after stale saves", got.Data.Images, []imageMetaResp{kept})
}

func TestTicketUnsavedEditDefaultsImagesToEmptyArray(t *testing.T) {
	prepare(t)
	engine := newRouter()
	created := createTicket(t, engine, ticket.StatusDraft)

	body := fmt.Sprintf(`{"recordId":%q,"ticketId":%q,"title":"t","home":"h","description":"d","editedAt":1}`, ticketEditRecord1, created.RecordId)
	resp := decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/save", body))
	if resp.Error {
		t.Fatalf("save: %+v", resp)
	}
	requireEmptyImages(t, "default unsaved edit save", resp.Data.Images)
	raw := serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+created.RecordId, "")
	if !strings.Contains(raw.Body.String(), `"images":[]`) {
		t.Fatalf("get body %s lacks empty images array", raw.Body.String())
	}
}

func TestNewTicketUnsavedEditDefaultsImagesToEmptyArray(t *testing.T) {
	prepare(t)
	engine := newRouter()

	saved := postNewTicketEditSave(t, engine, newEditRecord1, "t", "h", "d", ticket.StatusDraft, 1)
	if saved.Error {
		t.Fatalf("save: %+v", saved)
	}
	raw := serve(t, engine, http.MethodGet, "/edit-draft/new/list", "")
	var decoded struct {
		Data struct {
			Edits []unsavedEditImageEntryResp `json:"edits"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(decoded.Data.Edits) != 1 {
		t.Fatalf("list body = %s", raw.Body.String())
	}
	requireEmptyImages(t, "default new unsaved edit", decoded.Data.Edits[0].Images)
}

func TestTicketUnsavedEditOmitsImageIdsThatNoLongerResolve(t *testing.T) {
	db := prepare(t)
	engine := newRouter()
	kept := uploadTestImage(t, engine, "kept.png", testPNG())
	dropped := uploadTestImage(t, engine, "dropped.png", testPNG())
	created := createTicket(t, engine, ticket.StatusDraft)

	saved := postTicketEditSaveWithImages(t, engine, created.RecordId, ticketEditRecord1, "Edited", []string{kept.Id, dropped.Id}, 100)
	if saved.Error {
		t.Fatalf("save unsaved edit: %+v", saved)
	}
	if err := db.Exec("DELETE FROM "+ticket.TableTicketImage+" WHERE record_id = ?", dropped.Id).Error; err != nil {
		t.Fatalf("delete image row: %v", err)
	}
	got := decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+created.RecordId, ""))
	if got.Error {
		t.Fatalf("get unsaved edit: %+v", got)
	}
	requireImagesEqual(t, "resolved images", got.Data.Images, []imageMetaResp{kept})
}

func jsonHasKey(raw []byte, key string) bool {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return false
	}
	_, ok := obj[key]
	return ok
}

func overLimitImageIds() []string {
	ids := make([]string, 21)
	for i := range ids {
		ids[i] = fmt.Sprintf("20123456789ABCDEFGHJKMNPQR%s", string(rune('A'+i)))
	}
	return ids
}

func TestTicketUnsavedEditImageValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	own := uploadTestImage(t, engine, "own.png", testPNG())
	unbound := uploadTestImage(t, engine, "unbound.png", testPNG())
	foreign := uploadTestImage(t, engine, "foreign.png", testPNG())
	target := createTicketWithImages(t, engine, "draft", []string{own.Id})
	if target.Error {
		t.Fatalf("create target: %+v", target)
	}
	owner := createTicketWithImages(t, engine, "draft", []string{foreign.Id})
	if owner.Error {
		t.Fatalf("create owner: %+v", owner)
	}

	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR0"}, "TICKET_IMAGE_NOT_FOUND"},
		{"duplicate", []string{unbound.Id, unbound.Id}, "VALIDATION_FAILED"},
		{"malformed", []string{""}, "VALIDATION_FAILED"},
		{"foreign", []string{unbound.Id, foreign.Id}, "VALIDATION_FAILED"},
		{"over limit", overLimitImageIds(), "VALIDATION_FAILED"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := postTicketEditSaveWithImages(t, engine, target.Data.Id, ticketEditRecord1, "t", c.ids, 1)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want errorCode %q", resp, c.code)
			}
		})
	}
	got := decodeResp[unsavedEditImageEntryResp](t, serve(t, engine, http.MethodGet, "/edit-draft/ticket?ticketId="+target.Data.Id, ""))
	if got.Error || got.Data.RecordId != "" {
		t.Fatalf("unsaved edit after rejected saves = %+v, %+v; want null data", got.Data, got.Error)
	}

	ok := postTicketEditSaveWithImages(t, engine, target.Data.Id, ticketEditRecord1, "t", []string{own.Id, unbound.Id}, 2)
	if ok.Error {
		t.Fatalf("save with own and unbound images: %+v", ok)
	}
	requireImagesEqual(t, "accepted unsaved edit", ok.Data.Images, []imageMetaResp{own, unbound})
}

func TestNewTicketUnsavedEditImageValidation(t *testing.T) {
	prepare(t)
	engine := newRouter()
	unbound := uploadTestImage(t, engine, "unbound.png", testPNG())
	attached := uploadTestImage(t, engine, "attached.png", testPNG())
	owner := createTicketWithImages(t, engine, "draft", []string{attached.Id})
	if owner.Error {
		t.Fatalf("create owner: %+v", owner)
	}

	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR0"}, "TICKET_IMAGE_NOT_FOUND"},
		{"duplicate", []string{unbound.Id, unbound.Id}, "VALIDATION_FAILED"},
		{"malformed", []string{""}, "VALIDATION_FAILED"},
		{"attached", []string{attached.Id}, "VALIDATION_FAILED"},
		{"over limit", overLimitImageIds(), "VALIDATION_FAILED"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := postNewTicketEditSaveWithImages(t, engine, newEditRecord1, "t", c.ids, 1)
			if !resp.Error || resp.ErrorCode != c.code {
				t.Fatalf("response = %+v, want errorCode %q", resp, c.code)
			}
		})
	}
	list := decodeResp[struct {
		Edits []unsavedEditImageEntryResp `json:"edits"`
	}](t, serve(t, engine, http.MethodGet, "/edit-draft/new/list", ""))
	if list.Error || len(list.Data.Edits) != 0 {
		t.Fatalf("unsaved edits after rejected saves = %+v, %+v; want empty", list.Data, list.Error)
	}

	ok := postNewTicketEditSaveWithImages(t, engine, newEditRecord1, "t", []string{unbound.Id}, 2)
	if ok.Error {
		t.Fatalf("save with unbound image: %+v", ok)
	}
	requireImagesEqual(t, "accepted new unsaved edit", ok.Data.Images, []imageMetaResp{unbound})
}

func requireImageAvailable(t *testing.T, engine *gin.Engine, img imageMetaResp) {
	t.Helper()
	rec := serve(t, engine, http.MethodGet, img.Url, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("image %s download status = %d body=%s, want 200", img.Id, rec.Code, rec.Body.String())
	}
}

func requireImageGone(t *testing.T, engine *gin.Engine, img imageMetaResp) {
	t.Helper()
	rec := serve(t, engine, http.MethodGet, img.Url, "")
	if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("image %s is still available (status %d, content-type %q)", img.Id, rec.Code, rec.Header().Get("Content-Type"))
	}
	resp := decodeResp[any](t, rec)
	if !resp.Error || resp.ErrorCode != "TICKET_IMAGE_NOT_FOUND" {
		t.Fatalf("image %s download = %+v, want TICKET_IMAGE_NOT_FOUND", img.Id, resp)
	}
}

func TestDiscardTicketEditEndpointReleasesUnboundUnreferencedImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	attached := uploadTestImage(t, engine, "attached.png", testPNG())
	released := uploadTestImage(t, engine, "released.png", testPNG())
	shared := uploadTestImage(t, engine, "shared.png", testPNG())
	target := createTicketWithImages(t, engine, "draft", []string{attached.Id})
	if target.Error {
		t.Fatalf("create target: %+v", target)
	}

	if resp := postTicketEditSaveWithImages(t, engine, target.Data.Id, ticketEditRecord1, "t", []string{attached.Id, released.Id, shared.Id}, 1); resp.Error {
		t.Fatalf("save ticket unsaved edit: %+v", resp)
	}
	if resp := postNewTicketEditSaveWithImages(t, engine, newEditRecord1, "new", []string{shared.Id}, 2); resp.Error {
		t.Fatalf("save new unsaved edit: %+v", resp)
	}
	discard := decodeResp[EmptyRes](t, serve(t, engine, http.MethodPost, "/edit-draft/ticket/discard", fmt.Sprintf(`{"recordId":%q}`, ticketEditRecord1)))
	if discard.Error {
		t.Fatalf("discard: %+v", discard)
	}
	requireImageGone(t, engine, released)
	requireImageAvailable(t, engine, shared)
	requireImageAvailable(t, engine, attached)
	requireImagesEqual(t, "attached Ticket Images", listTicketEntry(t, engine, target.Data.Id).Images, []imageMetaResp{attached})
}

func TestDiscardNewTicketEditEndpointReleasesUnboundUnreferencedImages(t *testing.T) {
	prepare(t)
	engine := newRouter()
	released := uploadTestImage(t, engine, "released.png", testPNG())
	shared := uploadTestImage(t, engine, "shared.png", testPNG())
	attached := uploadTestImage(t, engine, "attached.png", testPNG())
	target := createTicketWithImages(t, engine, "draft", []string{attached.Id})
	if target.Error {
		t.Fatalf("create target: %+v", target)
	}

	if resp := postNewTicketEditSaveWithImages(t, engine, newEditRecord1, "new", []string{released.Id, shared.Id}, 1); resp.Error {
		t.Fatalf("save new unsaved edit: %+v", resp)
	}
	if resp := postTicketEditSaveWithImages(t, engine, target.Data.Id, ticketEditRecord1, "t", []string{shared.Id}, 2); resp.Error {
		t.Fatalf("save ticket unsaved edit: %+v", resp)
	}
	discard := decodeResp[EmptyRes](t, serve(t, engine, http.MethodPost, "/edit-draft/new/discard", fmt.Sprintf(`{"recordId":%q}`, newEditRecord1)))
	if discard.Error {
		t.Fatalf("discard: %+v", discard)
	}
	requireImageGone(t, engine, released)
	requireImageAvailable(t, engine, shared)
	requireImageAvailable(t, engine, attached)
}
