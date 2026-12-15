// Seam: ticket domain service — comment append and list rules against a real temporary SQLite database.
package ticket

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
)

func TestAppendCommentStoresTrimmedCommentAndReturnsServerTime(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	before := atom.Now()
	created, err := AppendComment(rail, db, seeded.RecordId, "  first note  ")
	if err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	after := atom.Now()
	if created.Content != "first note" {
		t.Fatalf("content = %q, want trimmed %q", created.Content, "first note")
	}
	if created.Time.IsZero() {
		t.Fatal("comment time is zero, want server time")
	}
	if created.Time.Before(before) || created.Time.After(after) {
		t.Fatalf("time = %v, want between %v and %v", created.Time, before, after)
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 {
		t.Fatalf("comments = %+v, want one", comments)
	}
	if comments[0].Content != "first note" {
		t.Fatalf("stored content = %q, want %q", comments[0].Content, "first note")
	}
	if comments[0].Time.UnixMilli() != created.Time.UnixMilli() {
		t.Fatalf("stored time = %v, want %v", comments[0].Time, created.Time)
	}
}

func TestAppendCommentRejectsBlankContentBeforeLookup(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	for _, content := range []string{"", "   ", "\t\n"} {
		t.Run("unknown id "+content, func(t *testing.T) {
			_, err := AppendComment(rail, db, "424242", content)
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("AppendComment blank content on unknown id err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
			}
		})
		t.Run("existing id "+content, func(t *testing.T) {
			_, err := AppendComment(rail, db, seeded.RecordId, content)
			if code := errorCode(err); code != ErrCodeValidationFailed {
				t.Fatalf("AppendComment blank content err = %v (code %q), want %q", err, code, ErrCodeValidationFailed)
			}
		})
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 0 {
		t.Fatalf("comments = %+v, want none after rejected appends", comments)
	}
}

func TestAppendCommentRejectsDeletedTicket(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)
	if _, err := Delete(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := AppendComment(rail, db, seeded.RecordId, "note")
	if code := errorCode(err); code != ErrCodeTicketReadOnly {
		t.Fatalf("AppendComment on deleted ticket err = %v (code %q), want %q", err, code, ErrCodeTicketReadOnly)
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 0 {
		t.Fatalf("comments = %+v, want none after rejected append", comments)
	}
}

func TestAppendCommentUnknownId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	_, err := AppendComment(rail, db, "424242", "note")
	if code := errorCode(err); code != ErrCodeTicketNotFound {
		t.Fatalf("AppendComment unknown id err = %v (code %q), want %q", err, code, ErrCodeTicketNotFound)
	}
}

func TestAppendCommentAcceptsEveryNonDeletedStatus(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, status := range []string{StatusDraft, StatusReady, StatusFollowed, StatusDone, StatusClosed} {
		t.Run(status, func(t *testing.T) {
			seeded := seedTicket(t, db, status)
			created, err := AppendComment(rail, db, seeded.RecordId, "  "+status+" note  ")
			if err != nil {
				t.Fatalf("AppendComment in status %s: %v", status, err)
			}
			if created.Content != status+" note" {
				t.Fatalf("content = %q, want %q", created.Content, status+" note")
			}
			comments, err := ListComments(rail, db, seeded.RecordId)
			if err != nil {
				t.Fatalf("ListComments: %v", err)
			}
			if len(comments) != 1 || comments[0].Content != status+" note" {
				t.Fatalf("comments = %+v, want one comment %q", comments, status+" note")
			}
		})
	}
}

func TestAppendCommentHasNoLengthCap(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	long := strings.Repeat("x", 26000)

	created, err := AppendComment(rail, db, seeded.RecordId, long)
	if err != nil {
		t.Fatalf("AppendComment long content: %v", err)
	}
	if created.Content != long {
		t.Fatalf("content length = %d, want %d", len(created.Content), len(long))
	}
	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Content != long {
		t.Fatalf("stored comment length = %d, want %d", len(comments[0].Content), len(long))
	}
}

func TestListCommentsReturnsNewestFirst(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	for _, content := range []string{"first", "second", "third"} {
		if _, err := AppendComment(rail, db, seeded.RecordId, content); err != nil {
			t.Fatalf("AppendComment %q: %v", content, err)
		}
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	want := []string{"third", "second", "first"}
	if len(comments) != len(want) {
		t.Fatalf("comments = %+v, want %v", comments, want)
	}
	for i, content := range want {
		if comments[i].Content != content {
			t.Fatalf("comments[%d] = %q, want %q (newest first)", i, comments[i].Content, content)
		}
	}
}

func TestListCommentsEmptyArrayForTicketWithoutComments(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if comments == nil {
		t.Fatal("comments = nil, want empty array")
	}
	if len(comments) != 0 {
		t.Fatalf("comments = %+v, want empty", comments)
	}
}

func TestListCommentsAllowsDeletedTicket(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	if _, err := AppendComment(rail, db, seeded.RecordId, "before delete"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	if _, err := Delete(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments deleted: %v", err)
	}
	if len(comments) != 1 || comments[0].Content != "before delete" {
		t.Fatalf("comments = %+v, want the comment before delete", comments)
	}
}

func TestListCommentsUnknownOrMissingId(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()

	for _, id := range []string{"424242", ""} {
		t.Run("id "+id, func(t *testing.T) {
			_, err := ListComments(rail, db, id)
			if code := errorCode(err); code != ErrCodeTicketNotFound {
				t.Fatalf("ListComments %q err = %v (code %q), want %q", id, err, code, ErrCodeTicketNotFound)
			}
		})
	}
}

func TestAppendCommentOnlyChangesCommentsColumn(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)
	if _, err := Transition(rail, db, seeded.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition to ready: %v", err)
	}
	if _, err := Transition(rail, db, seeded.RecordId, StatusFollowed, "why it is followed"); err != nil {
		t.Fatalf("Transition to followed: %v", err)
	}
	before := ticketThroughList(t, rail, db, seeded.RecordId)
	time.Sleep(10 * time.Millisecond)

	if _, err := AppendComment(rail, db, seeded.RecordId, "extra note"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	after := ticketThroughList(t, rail, db, seeded.RecordId)
	if !after.UpdatedAt.Equal(before.UpdatedAt.Unwrap()) {
		t.Fatalf("updatedAt = %v, want unchanged %v", after.UpdatedAt, before.UpdatedAt)
	}
	if after.Title != before.Title || after.Home != before.Home || after.Description != before.Description {
		t.Fatalf("fields = %+v, want unchanged %+v", after, before)
	}
	if after.Status != before.Status || after.FollowedRemark != before.FollowedRemark || after.DoneRemark != before.DoneRemark {
		t.Fatalf("status/remarks = %+v, want unchanged %+v", after, before)
	}
	if after.CreatedAt.UnixMilli() != before.CreatedAt.UnixMilli() {
		t.Fatalf("createdAt = %v, want unchanged %v", after.CreatedAt, before.CreatedAt)
	}
	if after.Editable != before.Editable || after.Deletable != before.Deletable || after.Restorable != before.Restorable {
		t.Fatalf("flags = %+v, want unchanged %+v", after, before)
	}
}

func TestCommentsSurviveStatusUpdateDeleteAndRestore(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusDraft)

	if _, err := AppendComment(rail, db, seeded.RecordId, "keep me"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}
	check := func(step string) {
		t.Helper()
		comments, err := ListComments(rail, db, seeded.RecordId)
		if err != nil {
			t.Fatalf("ListComments after %s: %v", step, err)
		}
		if len(comments) != 1 || comments[0].Content != "keep me" {
			t.Fatalf("comments after %s = %+v, want kept comment", step, comments)
		}
	}

	if _, err := Update(rail, db, UpdateParam{RecordId: seeded.RecordId, Title: "Edited", Home: "home", Description: "desc"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	check("update")
	if _, err := Transition(rail, db, seeded.RecordId, StatusReady, ""); err != nil {
		t.Fatalf("Transition ready: %v", err)
	}
	check("status")
	if _, err := Delete(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	check("delete")
	if _, err := Restore(rail, db, seeded.RecordId); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	check("restore")
}

func TestKeywordSearchIgnoresCommentContent(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)
	if _, err := AppendComment(rail, db, seeded.RecordId, "uniquecommentword"); err != nil {
		t.Fatalf("AppendComment: %v", err)
	}

	res, err := List(rail, db, ListParam{Keyword: "uniquecommentword"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 0 || len(res.Tickets) != 0 {
		t.Fatalf("search matched comments = %+v, want none", res)
	}
	res, err = List(rail, db, ListParam{Keyword: "ticket"})
	if err != nil {
		t.Fatalf("List title: %v", err)
	}
	if res.Total != 1 || len(res.Tickets) != 1 || res.Tickets[0].RecordId != seeded.RecordId {
		t.Fatalf("title search = %+v, want the ticket", res)
	}
}

func TestAutoMigrateAddsCommentsDefaultEmptyArray(t *testing.T) {
	db, err := sqlite.NewConn(filepath.Join(t.TempDir(), "legacy.db"), false)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	legacy := `CREATE TABLE ticket (
		record_id text(27) PRIMARY KEY,
		title text NOT NULL,
		home text NOT NULL,
		description text NOT NULL DEFAULT '',
		status text NOT NULL,
		trace_id text(32) NOT NULL DEFAULT '',
		created_at datetime,
		created_by text(255) NOT NULL DEFAULT '',
		updated_at datetime,
		updated_by text(255) NOT NULL DEFAULT '',
		deleted numeric NOT NULL DEFAULT 0
	)`
	if err := db.Exec(legacy).Error; err != nil {
		t.Fatalf("create legacy table: %v", err)
	}
	const legacyId = "201M9SR9ZX1ACCWSRVHM6RW6PY0"
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status) VALUES (?, 'old', 'h', 'd', 'done')`, legacyId).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	if err := AutoMigrate(db); err != nil {
		t.Fatalf("migrate legacy table: %v", err)
	}

	var got string
	if err := db.Raw(`SELECT comments FROM ticket WHERE record_id = ?`, legacyId).Scan(&got).Error; err != nil {
		t.Fatalf("select legacy comments: %v", err)
	}
	if got != "[]" {
		t.Fatalf("legacy comments default = %q, want %q", got, "[]")
	}

	const rawId = "201M9SR9ZX1ACCWSRVHM6RW6PY1"
	if err := db.Exec(`INSERT INTO ticket (record_id, title, home, description, status) VALUES (?, 'raw', 'h', 'd', 'draft')`, rawId).Error; err != nil {
		t.Fatalf("insert raw row omitting comments: %v", err)
	}
	if err := db.Raw(`SELECT comments FROM ticket WHERE record_id = ?`, rawId).Scan(&got).Error; err != nil {
		t.Fatalf("select raw comments: %v", err)
	}
	if got != "[]" {
		t.Fatalf("raw insert comments default = %q, want %q", got, "[]")
	}

	comments, err := ListComments(miso.EmptyRail(), db, legacyId)
	if err != nil {
		t.Fatalf("ListComments legacy row: %v", err)
	}
	if comments == nil || len(comments) != 0 {
		t.Fatalf("legacy comments = %+v, want empty array", comments)
	}
}

func TestConcurrentAppendsKeepEveryComment(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	seeded := seedTicket(t, db, StatusReady)

	const attempts = 8
	var wg sync.WaitGroup
	errsCh := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := AppendComment(rail, db, seeded.RecordId, fmt.Sprintf("note %d", i))
			errsCh <- err
		}(i)
	}
	wg.Wait()
	close(errsCh)
	for err := range errsCh {
		if err != nil {
			t.Fatalf("AppendComment: %v", err)
		}
	}

	comments, err := ListComments(rail, db, seeded.RecordId)
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if len(comments) != attempts {
		t.Fatalf("comments = %d, want %d", len(comments), attempts)
	}
	seen := make(map[string]bool, attempts)
	for _, comment := range comments {
		seen[comment.Content] = true
	}
	for i := 0; i < attempts; i++ {
		if !seen[fmt.Sprintf("note %d", i)] {
			t.Fatalf("missing comment %q in %+v", fmt.Sprintf("note %d", i), comments)
		}
	}
}
