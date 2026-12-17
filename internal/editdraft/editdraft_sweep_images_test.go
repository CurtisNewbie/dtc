// Seam: editdraft domain sweep — unsaved edit expiry followed by abandoned unbound Ticket Image
// cleanup against a real temporary SQLite database.
package editdraft

import (
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"gorm.io/gorm"
)

const sweepRetentionMillis = int64(7 * 24 * 60 * 60 * 1000)

func ageImage(t *testing.T, db *gorm.DB, id string, createdAtMillis int64) {
	t.Helper()
	if err := db.Table(ticket.TableTicketImage).
		Where("record_id = ?", id).
		Update("created_at", atom.WrapTime(time.UnixMilli(createdAtMillis))).Error; err != nil {
		t.Fatalf("age image %s to %d: %v", id, createdAtMillis, err)
	}
}

func uploadAgedImage(t *testing.T, rail miso.Rail, db *gorm.DB, filename string, createdAtMillis int64) ticket.TicketImage {
	t.Helper()
	img := uploadEditImage(t, rail, db, filename)
	ageImage(t, db, img.RecordId, createdAtMillis)
	return img
}

func assertImageDeleted(t *testing.T, rail miso.Rail, db *gorm.DB, id string) {
	t.Helper()
	if _, err := ticket.DownloadImage(rail, db, id); errorCode(err) != ticket.ErrCodeTicketImageNotFound {
		t.Fatalf("image %s err = %v (code %q), want deleted (%q)", id, err, errorCode(err), ticket.ErrCodeTicketImageNotFound)
	}
}

func assertImageKept(t *testing.T, rail miso.Rail, db *gorm.DB, id string) {
	t.Helper()
	if _, err := ticket.DownloadImage(rail, db, id); err != nil {
		t.Fatalf("image %s should remain downloadable: %v", id, err)
	}
}

func TestSweepDeletesExpiredUnboundImagesAtCutoffBoundary(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	cutoff := now - sweepRetentionMillis

	old := uploadAgedImage(t, rail, db, "old.png", cutoff-1)
	exact := uploadAgedImage(t, rail, db, "exact.png", cutoff)
	recent := uploadAgedImage(t, rail, db, "recent.png", cutoff+1)

	if err := Sweep(rail, db, now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	assertImageDeleted(t, rail, db, old.RecordId)
	assertImageKept(t, rail, db, exact.RecordId)
	assertImageKept(t, rail, db, recent.RecordId)
}

func TestSweepProtectsImagesReferencedByRemainingUnsavedEdits(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	oldAt := now - sweepRetentionMillis - 1000

	orphan := uploadAgedImage(t, rail, db, "orphan.png", oldAt)
	ticketEditImg := uploadAgedImage(t, rail, db, "ticket-edit.png", oldAt)
	newEditImg := uploadAgedImage(t, rail, db, "new-edit.png", oldAt)
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)

	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR0", TicketId: target.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: now - 1000,
		ImageIds: []string{ticketEditImg.RecordId},
	}); err != nil {
		t.Fatalf("save ticket edit: %v", err)
	}
	if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR1", Title: "t", Home: "h", Description: "d",
		Status: ticket.StatusDraft, EditedAt: now - 1000,
		ImageIds: []string{newEditImg.RecordId},
	}); err != nil {
		t.Fatalf("save new ticket edit: %v", err)
	}

	if err := Sweep(rail, db, now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	assertImageDeleted(t, rail, db, orphan.RecordId)
	assertImageKept(t, rail, db, ticketEditImg.RecordId)
	assertImageKept(t, rail, db, newEditImg.RecordId)
}

func TestSweepPreservesAttachedImagesIncludingDeletedAndDoneTickets(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	oldAt := now - sweepRetentionMillis - 1000

	orphan := uploadAgedImage(t, rail, db, "orphan.png", oldAt)

	activeImg := uploadEditImage(t, rail, db, "active.png")
	createTicketWithImages(t, rail, db, ticket.StatusDraft, []string{activeImg.RecordId})
	ageImage(t, db, activeImg.RecordId, oldAt)

	deletedImg := uploadEditImage(t, rail, db, "deleted.png")
	deletedTicket := createTicketWithImages(t, rail, db, ticket.StatusReady, []string{deletedImg.RecordId})
	if _, err := ticket.Delete(rail, db, deletedTicket.RecordId); err != nil {
		t.Fatalf("delete ticket: %v", err)
	}
	ageImage(t, db, deletedImg.RecordId, oldAt)

	doneImg := uploadEditImage(t, rail, db, "done.png")
	doneTicket := createTicketWithImages(t, rail, db, ticket.StatusReady, []string{doneImg.RecordId})
	if _, err := ticket.Transition(rail, db, doneTicket.RecordId, ticket.StatusFollowed, ""); err != nil {
		t.Fatalf("transition followed: %v", err)
	}
	if _, err := ticket.Transition(rail, db, doneTicket.RecordId, ticket.StatusDone, ""); err != nil {
		t.Fatalf("transition done: %v", err)
	}
	ageImage(t, db, doneImg.RecordId, oldAt)

	if err := Sweep(rail, db, now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	assertImageKept(t, rail, db, activeImg.RecordId)
	assertImageKept(t, rail, db, deletedImg.RecordId)
	assertImageKept(t, rail, db, doneImg.RecordId)
	assertImageDeleted(t, rail, db, orphan.RecordId)
}

func TestSweepDeletesExpiredUnsavedEditsBeforeImageSweep(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	oldAt := now - sweepRetentionMillis - 1000

	expiryImg := uploadAgedImage(t, rail, db, "expired-ticket-edit.png", oldAt)
	newExpiryImg := uploadAgedImage(t, rail, db, "expired-new-edit.png", oldAt)
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)

	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR0", TicketId: target.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: oldAt,
		ImageIds: []string{expiryImg.RecordId},
	}); err != nil {
		t.Fatalf("save expired ticket edit: %v", err)
	}
	if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR1", Title: "t", Home: "h", Description: "d",
		Status: ticket.StatusDraft, EditedAt: oldAt,
		ImageIds: []string{newExpiryImg.RecordId},
	}); err != nil {
		t.Fatalf("save expired new ticket edit: %v", err)
	}
	trigger := `CREATE TRIGGER sweep_after_expired_unsaved_edits BEFORE DELETE ON ` + ticket.TableTicketImage + `
		WHEN EXISTS (SELECT 1 FROM ` + TableTicketEdit + ` WHERE record_id = '20123456789ABCDEFGHJKMNPQR0')
		  OR EXISTS (SELECT 1 FROM ` + TableNewTicketEdit + ` WHERE record_id = '20123456789ABCDEFGHJKMNPQR1')
		BEGIN SELECT RAISE(ABORT, 'expired unsaved edit still present'); END`
	if err := db.Exec(trigger).Error; err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	if err := Sweep(rail, db, now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	if got, err := GetTicketEdit(rail, db, target.RecordId); err != nil || got != nil {
		t.Fatalf("expired ticket edit = %+v, %v; want nil", got, err)
	}
	if edits, err := ListNewTicketEdits(rail, db); err != nil || len(edits) != 0 {
		t.Fatalf("expired new ticket edits = %+v, %v; want empty", edits, err)
	}
	assertImageDeleted(t, rail, db, expiryImg.RecordId)
	assertImageDeleted(t, rail, db, newExpiryImg.RecordId)
}

func TestSweepRollsBackExpiredUnsavedEditsWhenImageSweepFails(t *testing.T) {
	db, rail := newDB(t)
	now := int64(2_000_000_000_000)
	oldAt := now - sweepRetentionMillis - 1000
	img := uploadAgedImage(t, rail, db, "expired-failing.png", oldAt)
	target := createTicketWithImages(t, rail, db, ticket.StatusDraft, nil)

	if _, err := SaveTicketEdit(rail, db, TicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR0", TicketId: target.RecordId,
		Title: "t", Home: "h", Description: "d", EditedAt: oldAt,
		ImageIds: []string{img.RecordId},
	}); err != nil {
		t.Fatalf("save expired ticket edit: %v", err)
	}
	if _, err := SaveNewTicketEdit(rail, db, NewTicketEditParam{
		RecordId: "20123456789ABCDEFGHJKMNPQR1", Title: "t", Home: "h", Description: "d",
		Status: ticket.StatusDraft, EditedAt: oldAt,
		ImageIds: []string{img.RecordId},
	}); err != nil {
		t.Fatalf("save expired new ticket edit: %v", err)
	}
	if err := db.Exec(`CREATE TRIGGER fail_sweep_image BEFORE DELETE ON ` + ticket.TableTicketImage +
		` WHEN OLD.record_id = '` + img.RecordId + `' BEGIN SELECT RAISE(ABORT, 'sweep failed'); END`).Error; err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	if err := Sweep(rail, db, now); err == nil {
		t.Fatal("Sweep should fail when image delete fails")
	}
	if got, err := GetTicketEdit(rail, db, target.RecordId); err != nil || got == nil {
		t.Fatalf("expired ticket unsaved edit after failed sweep = %+v, %v; want restored", got, err)
	}
	if edits, err := ListNewTicketEdits(rail, db); err != nil || len(edits) != 1 {
		t.Fatalf("expired new ticket edits after failed sweep = %+v, %v; want restored", edits, err)
	}
	assertImageKept(t, rail, db, img.RecordId)
}

func TestSweepSucceedsWithNoUnsavedEditsOrImages(t *testing.T) {
	db, rail := newDB(t)
	if err := Sweep(rail, db, int64(2_000_000_000_000)); err != nil {
		t.Fatalf("Sweep empty: %v", err)
	}
	edits, err := ListNewTicketEdits(rail, db)
	if err != nil || len(edits) != 0 {
		t.Fatalf("new ticket edits = %+v, %v; want empty", edits, err)
	}
	if edits, err := ListTicketEdits(rail, db); err != nil || len(edits) != 0 {
		t.Fatalf("ticket edits = %+v, %v; want empty", edits, err)
	}
}
