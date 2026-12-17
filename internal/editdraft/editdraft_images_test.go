// Seam: editdraft domain service — unsaved edit image validation, resolution and discard release
// against a real temporary SQLite database.
package editdraft

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

func uploadEditImage(t *testing.T, rail miso.Rail, db *gorm.DB, filename string) ticket.TicketImage {
	t.Helper()
	img, err := ticket.UploadImage(rail, db, ticket.UploadImageParam{
		Filename: filename,
		Data:     append([]byte("\x89PNG\r\n\x1a\n"), []byte(filename+"-bytes")...),
	})
	if err != nil {
		t.Fatalf("upload image %q: %v", filename, err)
	}
	return img
}

func createTicketWithImages(t *testing.T, rail miso.Rail, db *gorm.DB, status string, imageIds []string) ticket.Entry {
	t.Helper()
	entry, err := ticket.Create(rail, db, ticket.CreateParam{
		Title:       "Ticket",
		Home:        "ticketbox",
		Description: "desc",
		Status:      status,
		ImageIds:    imageIds,
	})
	if err != nil {
		t.Fatalf("create ticket with images %v: %v", imageIds, err)
	}
	return entry
}

func overLimitImageIds() []string {
	ids := make([]string, 21)
	for i := range ids {
		ids[i] = fmt.Sprintf("20123456789ABCDEFGHJKMNPQR%s", string(rune('A'+i)))
	}
	return ids
}

func TestSaveNewTicketEditAllowsImageOnlyUnsavedEdit(t *testing.T) {
	db, rail := newDB(t)
	img := uploadEditImage(t, rail, db, "only.png")
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: recordId, Title: "", Home: "", Description: "", Status: ticket.StatusDraft, EditedAt: 1,
		ImageIds: []string{img.RecordId},
	})
	if err != nil {
		t.Fatalf("save image-only unsaved edit: %v", err)
	}
	if entry.Title != "" || entry.Home != "" || entry.Description != "" {
		t.Fatalf("fields = %q/%q/%q, want empty", entry.Title, entry.Home, entry.Description)
	}
	if len(entry.Images) != 1 || entry.Images[0] != img {
		t.Fatalf("entry images = %+v, want [%+v]", entry.Images, img)
	}
	got, err := GetTicketEdit(rail, db, "")
	if err != nil || got != nil {
		t.Fatalf("unexpected ticket edit: %+v, %v", got, err)
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil || len(edits) != 1 || len(edits[0].Images) != 1 || edits[0].Images[0] != img {
		t.Fatalf("stored new ticket edits = %+v, %v; want image-only unsaved edit", edits, err)
	}

	long := strings.Repeat("x", ticket.MaxHomeLen+1)
	longTitle := strings.Repeat("x", ticket.MaxTitleLen+1)
	cases := map[string]NewTicketEditParam{
		"short record id": {RecordId: "abc", Title: "", Home: "", Description: "", Status: ticket.StatusDraft, EditedAt: 2, ImageIds: []string{img.RecordId}},
		"long title":      {RecordId: "", Title: longTitle, Home: "", Description: "", Status: ticket.StatusDraft, EditedAt: 2, ImageIds: []string{img.RecordId}},
		"long home":       {RecordId: "", Title: "", Home: long, Description: "", Status: ticket.StatusDraft, EditedAt: 2, ImageIds: []string{img.RecordId}},
		"done status":     {RecordId: "", Title: "", Home: "", Description: "", Status: ticket.StatusDone, EditedAt: 2, ImageIds: []string{img.RecordId}},
		"followed status": {RecordId: "", Title: "", Home: "", Description: "", Status: ticket.StatusFollowed, EditedAt: 2, ImageIds: []string{img.RecordId}},
	}
	for name, p := range cases {
		if p.RecordId == "" {
			p.RecordId = recordId
		}
		t.Run(name, func(t *testing.T) {
			_, err := SaveNewTicketEdit(rail, db, p)
			if code := errorCode(err); code != ticket.ErrCodeValidationFailed {
				t.Fatalf("err = %v (code %q), want %q", err, code, ticket.ErrCodeValidationFailed)
			}
		})
	}

	noImages, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR1", Title: "", Home: "", Description: "", Status: ticket.StatusDraft, EditedAt: 3,
	})
	if err == nil || errorCode(err) != ticket.ErrCodeValidationFailed {
		t.Fatalf("no-image unsaved edit with empty fields = %+v, %v; want VALIDATION_FAILED", noImages, err)
	}
}

func TestSaveNewTicketEditValidatesImageIds(t *testing.T) {
	db, rail := newDB(t)
	unbound := uploadEditImage(t, rail, db, "unbound.png")
	attached := uploadEditImage(t, rail, db, "attached.png")
	createTicketWithImages(t, rail, db, ticket.StatusDraft, []string{attached.RecordId})

	base := NewTicketEditParam{
		RecordId:    "20123456789ABCDEFGHJKMNPQR0",
		Title:       "t",
		Home:        "h",
		Description: "d",
		Status:      ticket.StatusDraft,
		EditedAt:    1,
	}
	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR1"}, ticket.ErrCodeTicketImageNotFound},
		{"duplicate", []string{unbound.RecordId, unbound.RecordId}, ticket.ErrCodeValidationFailed},
		{"malformed", []string{""}, ticket.ErrCodeValidationFailed},
		{"attached", []string{attached.RecordId}, ticket.ErrCodeValidationFailed},
		{"over limit", overLimitImageIds(), ticket.ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := base
			p.ImageIds = c.ids
			_, err := SaveNewTicketEdit(rail, db, p)
			if code := errorCode(err); code != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, code, c.code)
			}
		})
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil || len(edits) != 0 {
		t.Fatalf("edits after rejected saves = %+v, %v; want empty", edits, err)
	}

	entry, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: base.RecordId, Title: "t", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: 2,
		ImageIds: []string{unbound.RecordId},
	})
	if err != nil {
		t.Fatalf("save with unbound image: %v", err)
	}
	if len(entry.Images) != 1 || entry.Images[0] != unbound {
		t.Fatalf("entry images = %+v, want [%+v]", entry.Images, unbound)
	}
}

func TestSaveTicketEditValidatesImageIds(t *testing.T) {
	db, rail := newDB(t)
	unbound := uploadEditImage(t, rail, db, "unbound.png")
	own := uploadEditImage(t, rail, db, "own.png")
	foreign := uploadEditImage(t, rail, db, "foreign.png")
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, []string{own.RecordId})
	createTicketWithImages(t, rail, db, ticket.StatusDraft, []string{foreign.RecordId})

	base := TicketEditParam{
		RecordId:    "20123456789ABCDEFGHJKMNPQR0",
		TicketId:    target.RecordId,
		Title:       "t",
		Home:        "h",
		Description: "d",
		EditedAt:    1,
	}
	cases := []struct {
		name string
		ids  []string
		code string
	}{
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR1"}, ticket.ErrCodeTicketImageNotFound},
		{"duplicate", []string{unbound.RecordId, unbound.RecordId}, ticket.ErrCodeValidationFailed},
		{"malformed", []string{"  "}, ticket.ErrCodeValidationFailed},
		{"foreign", []string{unbound.RecordId, foreign.RecordId}, ticket.ErrCodeValidationFailed},
		{"over limit", overLimitImageIds(), ticket.ErrCodeValidationFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := base
			p.ImageIds = c.ids
			_, err := SaveTicketEdit(rail, db, p)
			if code := errorCode(err); code != c.code {
				t.Fatalf("err = %v (code %q), want %q", err, code, c.code)
			}
		})
	}
	if got, err := GetTicketEdit(rail, db, target.RecordId); err != nil || got != nil {
		t.Fatalf("unsaved edit after rejected saves = %+v, %v; want nil", got, err)
	}

	entry, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: base.RecordId, TicketId: target.RecordId, Title: "t", Home: "h", Description: "d", EditedAt: 2,
		ImageIds: []string{own.RecordId, unbound.RecordId},
	})
	if err != nil {
		t.Fatalf("save with own and unbound images: %v", err)
	}
	want := []ticket.TicketImage{own, unbound}
	if len(entry.Images) != len(want) || entry.Images[0] != want[0] || entry.Images[1] != want[1] {
		t.Fatalf("entry images = %+v, want %+v", entry.Images, want)
	}
	got, err := GetTicketEdit(rail, db, target.RecordId)
	if err != nil || got == nil {
		t.Fatalf("get unsaved edit: %+v, %v", got, err)
	}
	if len(got.Images) != len(want) || got.Images[0] != want[0] || got.Images[1] != want[1] {
		t.Fatalf("stored images = %+v, want %+v", got.Images, want)
	}
}

func TestDiscardTicketEditReleasesUnreferencedUnboundImages(t *testing.T) {
	db, rail := newDB(t)
	attached := uploadEditImage(t, rail, db, "attached.png")
	released := uploadEditImage(t, rail, db, "released.png")
	shared := uploadEditImage(t, rail, db, "shared.png")
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, []string{attached.RecordId})
	other := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)

	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR0", TicketId: target.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: 1,
		ImageIds: []string{attached.RecordId, released.RecordId, shared.RecordId},
	}); err != nil {
		t.Fatalf("save target unsaved edit: %v", err)
	}
	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR1", TicketId: other.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: 2,
		ImageIds: []string{shared.RecordId},
	}); err != nil {
		t.Fatalf("save other unsaved edit: %v", err)
	}

	if err := DiscardTicketEdit(rail, db, "20123456789ABCDEFGHJKMNPQR0"); err != nil {
		t.Fatalf("discard target unsaved edit: %v", err)
	}
	if got, err := GetTicketEdit(rail, db, target.RecordId); err != nil || got != nil {
		t.Fatalf("target unsaved edit after discard = %+v, %v; want nil", got, err)
	}
	if _, err := ticket.DownloadImage(rail, db, released.RecordId); errorCode(err) != ticket.ErrCodeTicketImageNotFound {
		t.Fatalf("released image download err = %v (code %q), want %q", err, errorCode(err), ticket.ErrCodeTicketImageNotFound)
	}
	if _, err := ticket.DownloadImage(rail, db, shared.RecordId); err != nil {
		t.Fatalf("shared image should remain downloadable: %v", err)
	}
	dl, err := ticket.DownloadImage(rail, db, attached.RecordId)
	if err != nil {
		t.Fatalf("attached image should remain downloadable: %v", err)
	}
	if dl.RecordId != attached.RecordId {
		t.Fatalf("attached download = %+v, want id %s", dl, attached.RecordId)
	}
}

func TestDiscardNewTicketEditProtectsImagesReferencedByOtherUnsavedEdits(t *testing.T) {
	db, rail := newDB(t)
	released := uploadEditImage(t, rail, db, "released.png")
	otherTable := uploadEditImage(t, rail, db, "other-table.png")
	otherNew := uploadEditImage(t, rail, db, "other-new.png")
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)

	if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR0", Title: "t", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: 1,
		ImageIds: []string{released.RecordId, otherTable.RecordId, otherNew.RecordId},
	}); err != nil {
		t.Fatalf("save new unsaved edit: %v", err)
	}
	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR1", TicketId: target.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: 2,
		ImageIds: []string{otherTable.RecordId},
	}); err != nil {
		t.Fatalf("save ticket unsaved edit: %v", err)
	}
	if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR2", Title: "t", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: 3,
		ImageIds: []string{otherNew.RecordId},
	}); err != nil {
		t.Fatalf("save other new unsaved edit: %v", err)
	}

	if err := DiscardNewTicketEdit(rail, db, "20123456789ABCDEFGHJKMNPQR0"); err != nil {
		t.Fatalf("discard new unsaved edit: %v", err)
	}
	if _, err := ticket.DownloadImage(rail, db, released.RecordId); errorCode(err) != ticket.ErrCodeTicketImageNotFound {
		t.Fatalf("released image download err = %v (code %q), want %q", err, errorCode(err), ticket.ErrCodeTicketImageNotFound)
	}
	for _, img := range []ticket.TicketImage{otherTable, otherNew} {
		if _, err := ticket.DownloadImage(rail, db, img.RecordId); err != nil {
			t.Fatalf("image %s referenced by another unsaved edit should remain: %v", img.RecordId, err)
		}
	}
}

func TestImageLifecycleOperationsWaitForSharedLock(t *testing.T) {
	db, rail := newDB(t)
	const unsavedEditRecordId = "20123456789ABCDEFGHJKMNPQR0"
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)
	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: unsavedEditRecordId, TicketId: target.RecordId,
		Title: "unsaved edit", Home: "h", Description: "d", EditedAt: 1,
	}); err != nil {
		t.Fatalf("save unsaved edit: %v", err)
	}
	otherTarget := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)
	img := uploadEditImage(t, rail, db, "blocked.png")

	unlock := ticket.LockImageLifecycle()
	unlocked := false
	defer func() {
		if !unlocked {
			unlock()
		}
	}()
	saveDone := make(chan error, 1)
	go func() {
		_, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
			RecordId: "20123456789ABCDEFGHJKMNPQR1", Title: "t", Home: "h", Description: "d",
			Status: ticket.StatusDraft, EditedAt: 2, ImageIds: []string{img.RecordId},
		})
		saveDone <- err
	}()
	discardDone := make(chan error, 1)
	go func() {
		discardDone <- DiscardTicketEdit(rail, db, unsavedEditRecordId)
	}()
	saveTicketDone := make(chan error, 1)
	go func() {
		_, err := SaveTicketEdit(rail, db, TicketEditParam{
			RecordId: "20123456789ABCDEFGHJKMNPQR2", TicketId: otherTarget.RecordId,
			Title: "edited", Home: "h", Description: "d", EditedAt: 3, ImageIds: []string{img.RecordId},
		})
		saveTicketDone <- err
	}()
	sweepDone := make(chan error, 1)
	go func() {
		sweepDone <- Sweep(rail, db, time.Now().UnixMilli())
	}()

	doneByName := map[string]chan error{
		"SaveNewTicketEdit": saveDone,
		"SaveTicketEdit":    saveTicketDone,
		"DiscardTicketEdit": discardDone,
		"Sweep":             sweepDone,
	}
	for name, done := range doneByName {
		select {
		case err := <-done:
			t.Fatalf("%s completed while image lifecycle lock held: %v", name, err)
		case <-time.After(150 * time.Millisecond):
		}
	}

	unlock()
	unlocked = true
	for name, done := range doneByName {
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("%s after unlock: %v", name, err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s did not finish after image lifecycle unlock", name)
		}
	}
}

func TestDiscardTicketEditRollsBackWhenImageReleaseFails(t *testing.T) {
	db, rail := newDB(t)
	img := uploadEditImage(t, rail, db, "keep-unsaved-edit.png")
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"
	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: target.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: 1,
		ImageIds: []string{img.RecordId},
	}); err != nil {
		t.Fatalf("save unsaved edit: %v", err)
	}
	if err := db.Exec(`CREATE TRIGGER fail_image_release BEFORE DELETE ON ` + ticket.TableTicketImage +
		` WHEN OLD.record_id = '` + img.RecordId + `' BEGIN SELECT RAISE(ABORT, 'release failed'); END`).Error; err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	if err := DiscardTicketEdit(rail, db, recordId); err == nil {
		t.Fatal("discard should fail when image release fails")
	}
	got, err := GetTicketEdit(rail, db, target.RecordId)
	if err != nil || got == nil || got.RecordId != recordId {
		t.Fatalf("unsaved edit after failed discard = %+v, %v; want restored", got, err)
	}
	if _, err := ticket.DownloadImage(rail, db, img.RecordId); err != nil {
		t.Fatalf("image should remain after failed discard rollback: %v", err)
	}
}

func TestSaveNewTicketEditStaleSaveIgnoresInvalidImageIds(t *testing.T) {
	db, rail := newDB(t)
	kept := uploadEditImage(t, rail, db, "kept.png")
	vanished := uploadEditImage(t, rail, db, "vanished.png")
	if err := db.Exec("DELETE FROM "+ticket.TableTicketImage+" WHERE record_id = ?", vanished.RecordId).Error; err != nil {
		t.Fatalf("delete vanished image row: %v", err)
	}
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	first, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: recordId, Title: "first", Home: "h", Description: "d", Status: ticket.StatusDraft, EditedAt: 200,
		ImageIds: []string{kept.RecordId},
	})
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	cases := []struct {
		name string
		ids  []string
	}{
		{"unknown", []string{"20123456789ABCDEFGHJKMNPQR1"}},
		{"vanished", []string{vanished.RecordId}},
		{"duplicate", []string{kept.RecordId, kept.RecordId}},
		{"malformed", []string{"  "}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stored, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
				RecordId: recordId, Title: "stale", Home: "h2", Description: "d2", Status: ticket.StatusReady, EditedAt: 100,
				ImageIds: c.ids,
			})
			if err != nil {
				t.Fatalf("stale save with %s image ids: %v", c.name, err)
			}
			if !sameNewTicketEdit(stored, first) {
				t.Fatalf("stale save with %s returned %+v, want unchanged %+v", c.name, stored, first)
			}
			edits, err := ListNewTicketEdits(rail, db)
			if err != nil {
				t.Fatalf("list after stale save with %s: %v", c.name, err)
			}
			if len(edits) != 1 || !sameNewTicketEdit(edits[0], first) {
				t.Fatalf("stored after stale save with %s = %+v, want [%+v]", c.name, edits, first)
			}
		})
	}
}

func TestSaveTicketEditStaleSaveIgnoresInvalidImageIds(t *testing.T) {
	db, rail := newDB(t)
	kept := uploadEditImage(t, rail, db, "kept.png")
	vanished := uploadEditImage(t, rail, db, "vanished.png")
	if err := db.Exec("DELETE FROM "+ticket.TableTicketImage+" WHERE record_id = ?", vanished.RecordId).Error; err != nil {
		t.Fatalf("delete vanished image row: %v", err)
	}
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"

	first, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: target.RecordId, Title: "first", Home: "h", Description: "d", EditedAt: 200,
		ImageIds: []string{kept.RecordId},
	})
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	cases := []struct {
		name     string
		recordId string
		ids      []string
	}{
		{"unknown", recordId, []string{"20123456789ABCDEFGHJKMNPQR1"}},
		{"vanished", recordId, []string{vanished.RecordId}},
		{"duplicate", recordId, []string{kept.RecordId, kept.RecordId}},
		{"malformed", recordId, []string{"  "}},
		{"other record id", "20123456789ABCDEFGHJKMNPQR2", []string{"20123456789ABCDEFGHJKMNPQR1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stored, err := SaveTicketEdit(rail, db, TicketEditParam{
				RecordId: c.recordId, TicketId: target.RecordId, Title: "stale", Home: "h2", Description: "d2", EditedAt: 100,
				ImageIds: c.ids,
			})
			if err != nil {
				t.Fatalf("stale save with %s image ids: %v", c.name, err)
			}
			if !sameTicketEdit(stored, first) {
				t.Fatalf("stale save with %s returned %+v, want unchanged %+v", c.name, stored, first)
			}
			got, err := GetTicketEdit(rail, db, target.RecordId)
			if err != nil || got == nil {
				t.Fatalf("get after stale save with %s: %+v, %v", c.name, got, err)
			}
			if !sameTicketEdit(*got, first) {
				t.Fatalf("stored after stale save with %s = %+v, want %+v", c.name, *got, first)
			}
		})
	}
}

func TestDiscardTicketEditDeletesUnsavedEditRowBeforeReleasingImages(t *testing.T) {
	db, rail := newDB(t)
	img := uploadEditImage(t, rail, db, "staged.png")
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)
	const recordId = "20123456789ABCDEFGHJKMNPQR0"
	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: recordId, TicketId: target.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: 1,
		ImageIds: []string{img.RecordId},
	}); err != nil {
		t.Fatalf("save unsaved edit: %v", err)
	}
	trigger := fmt.Sprintf(`CREATE TRIGGER unsaved_edit_must_be_gone BEFORE DELETE ON %s
		WHEN EXISTS (SELECT 1 FROM %s WHERE record_id = '%s')
		BEGIN SELECT RAISE(ABORT, 'unsaved edit row still present'); END`,
		ticket.TableTicketImage, TableTicketEdit, recordId)
	if err := db.Exec(trigger).Error; err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	if err := DiscardTicketEdit(rail, db, recordId); err != nil {
		t.Fatalf("discard must remove unsaved edit row before deleting images: %v", err)
	}
	if _, err := ticket.DownloadImage(rail, db, img.RecordId); errorCode(err) != ticket.ErrCodeTicketImageNotFound {
		t.Fatalf("image after discard err = %v (code %q), want deleted", err, errorCode(err))
	}
}
