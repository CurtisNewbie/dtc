package editdraft

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/CurtisNewbie/dtc/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	TableTicketEdit    = "ticket_edit"
	TableNewTicketEdit = "new_ticket_edit"

	RecordIdLen      = 27
	RetentionMillis  = int64(7 * 24 * 60 * 60 * 1000)
	recordIdPrefix   = '2'
	recordIdAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

	recordIdFormatMsg = "RecordId must be %d characters: leading 2 and 26 Crockford base32 characters"
)

type ticketEdit struct {
	RecordId       string `gorm:"primaryKey;size:27"`
	TicketRecordId string `gorm:"not null;size:27;uniqueIndex"`
	Payload        string `gorm:"not null;type:text"`
	EditedAt       int64  `gorm:"not null;index"`
}

func (ticketEdit) TableName() string {
	return TableTicketEdit
}

type newTicketEdit struct {
	RecordId string `gorm:"primaryKey;size:27"`
	Payload  string `gorm:"not null;type:text"`
	EditedAt int64  `gorm:"not null;index"`
}

func (newTicketEdit) TableName() string {
	return TableNewTicketEdit
}

type ticketEditPayload struct {
	Title       string `json:"title"`
	Home        string `json:"home"`
	Description string `json:"description"`
}

type newTicketEditPayload struct {
	Title       string `json:"title"`
	Home        string `json:"home"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type TicketEditEntry struct {
	RecordId    string `json:"recordId"`
	TicketId    string `json:"ticketId"`
	Title       string `json:"title"`
	Home        string `json:"home"`
	Description string `json:"description"`
	EditedAt    int64  `json:"editedAt"`
}

type TicketEditParam struct {
	RecordId    string
	TicketId    string
	Title       string
	Home        string
	Description string
	EditedAt    int64
}

type NewTicketEditEntry struct {
	RecordId    string `json:"recordId"`
	Title       string `json:"title"`
	Home        string `json:"home"`
	Description string `json:"description"`
	Status      string `json:"status"`
	EditedAt    int64  `json:"editedAt"`
}

type NewTicketEditParam struct {
	RecordId    string
	Title       string
	Home        string
	Description string
	Status      string
	EditedAt    int64
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&ticketEdit{}); err != nil {
		return errs.Wrapf(err, "failed to migrate ticket_edit table")
	}
	if err := db.AutoMigrate(&newTicketEdit{}); err != nil {
		return errs.Wrapf(err, "failed to migrate new_ticket_edit table")
	}
	return nil
}

func SaveNewTicketEdit(rail miso.Rail, db *gorm.DB, p NewTicketEditParam) (NewTicketEditEntry, error) {
	title := strings.TrimSpace(p.Title)
	home := strings.TrimSpace(p.Home)
	description := strings.TrimSpace(p.Description)
	if err := validateNewTicketEdit(p.RecordId, title, home, description, p.Status); err != nil {
		return NewTicketEditEntry{}, err
	}
	payload, err := json.Marshal(newTicketEditPayload{
		Title:       title,
		Home:        home,
		Description: description,
		Status:      p.Status,
	})
	if err != nil {
		return NewTicketEditEntry{}, errs.Wrapf(err, "failed to encode new ticket edit payload")
	}
	row := newTicketEdit{
		RecordId: p.RecordId,
		Payload:  string(payload),
		EditedAt: p.EditedAt,
	}

	existing, err := loadNewByRecordId(rail, db, p.RecordId)
	if err != nil {
		return NewTicketEditEntry{}, err
	}
	if existing != nil {
		stored, err := newToEntry(*existing)
		if err != nil {
			return NewTicketEditEntry{}, err
		}
		if p.EditedAt <= stored.EditedAt {
			return stored, nil
		}
		if err := dbquery.NewQuery(rail, db).
			Table(TableNewTicketEdit).
			Eq("record_id", p.RecordId).
			Set("payload", row.Payload).
			Set("edited_at", row.EditedAt).
			UpdateAny(); err != nil {
			return NewTicketEditEntry{}, errs.Wrapf(err, "failed to update new ticket edit %s", p.RecordId)
		}
		return newTicketEditEntryFromFields(row, title, home, description, p.Status), nil
	}

	if _, err := dbquery.NewQuery(rail, db).Table(TableNewTicketEdit).Create(&row); err != nil {
		return NewTicketEditEntry{}, errs.Wrapf(err, "failed to create new ticket edit %s", p.RecordId)
	}
	return newTicketEditEntryFromFields(row, title, home, description, p.Status), nil
}

func ListNewTicketEdits(rail miso.Rail, db *gorm.DB) ([]NewTicketEditEntry, error) {
	rows := make([]newTicketEdit, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableNewTicketEdit).
		OrderDesc("edited_at").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list new ticket edits")
	}
	entries := make([]NewTicketEditEntry, 0, len(rows))
	for _, row := range rows {
		entry, err := newToEntry(row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func DiscardNewTicketEdit(rail miso.Rail, db *gorm.DB, recordId string) error {
	if err := dbquery.NewQuery(rail, db).
		Table(TableNewTicketEdit).
		Eq("record_id", recordId).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to discard new ticket edit %s", recordId)
	}
	return nil
}

func ListTicketEdits(rail miso.Rail, db *gorm.DB) ([]TicketEditEntry, error) {
	rows := make([]ticketEdit, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableTicketEdit).
		OrderDesc("edited_at").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list ticket edits")
	}
	entries := make([]TicketEditEntry, 0, len(rows))
	for _, row := range rows {
		entry, err := toEntry(row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func SaveTicketEdit(rail miso.Rail, db *gorm.DB, p TicketEditParam) (TicketEditEntry, error) {
	title := strings.TrimSpace(p.Title)
	home := strings.TrimSpace(p.Home)
	description := strings.TrimSpace(p.Description)
	if err := validateTicketEdit(p.RecordId, title, home); err != nil {
		return TicketEditEntry{}, err
	}
	tk, err := loadTicket(rail, db, p.TicketId)
	if err != nil {
		return TicketEditEntry{}, err
	}
	if err := ticket.EnsureEditable(tk); err != nil {
		return TicketEditEntry{}, err
	}

	payload, err := json.Marshal(ticketEditPayload{Title: title, Home: home, Description: description})
	if err != nil {
		return TicketEditEntry{}, errs.Wrapf(err, "failed to encode ticket edit payload")
	}
	row := ticketEdit{
		RecordId:       p.RecordId,
		TicketRecordId: p.TicketId,
		Payload:        string(payload),
		EditedAt:       p.EditedAt,
	}

	existingByTicket, err := loadByTicket(rail, db, p.TicketId)
	if err != nil {
		return TicketEditEntry{}, err
	}
	if existingByTicket != nil {
		stored, err := toEntry(*existingByTicket)
		if err != nil {
			return TicketEditEntry{}, err
		}
		if p.EditedAt <= stored.EditedAt {
			return stored, nil
		}
		if existingByTicket.RecordId == p.RecordId {
			if err := dbquery.NewQuery(rail, db).
				Table(TableTicketEdit).
				Eq("record_id", p.RecordId).
				Set("payload", row.Payload).
				Set("edited_at", row.EditedAt).
				UpdateAny(); err != nil {
				return TicketEditEntry{}, errs.Wrapf(err, "failed to update ticket edit %s", p.RecordId)
			}
			return ticketEditEntryFromFields(row, title, home, description), nil
		}
		if err := dbquery.NewQuery(rail, db).
			Table(TableTicketEdit).
			Eq("record_id", existingByTicket.RecordId).
			DeleteAny(); err != nil {
			return TicketEditEntry{}, errs.Wrapf(err, "failed to replace ticket edit %s", existingByTicket.RecordId)
		}
	}

	existingByRecord, err := loadByRecordId(rail, db, p.RecordId)
	if err != nil {
		return TicketEditEntry{}, err
	}
	if existingByRecord != nil {
		stored, err := toEntry(*existingByRecord)
		if err != nil {
			return TicketEditEntry{}, err
		}
		if p.EditedAt <= stored.EditedAt {
			return stored, nil
		}
		if err := dbquery.NewQuery(rail, db).
			Table(TableTicketEdit).
			Eq("record_id", p.RecordId).
			Set("ticket_record_id", p.TicketId).
			Set("payload", row.Payload).
			Set("edited_at", row.EditedAt).
			UpdateAny(); err != nil {
			return TicketEditEntry{}, errs.Wrapf(err, "failed to update ticket edit %s", p.RecordId)
		}
		return ticketEditEntryFromFields(row, title, home, description), nil
	}

	if _, err := dbquery.NewQuery(rail, db).Table(TableTicketEdit).Create(&row); err != nil {
		return TicketEditEntry{}, errs.Wrapf(err, "failed to create ticket edit %s", p.RecordId)
	}
	return ticketEditEntryFromFields(row, title, home, description), nil
}

func GetTicketEdit(rail miso.Rail, db *gorm.DB, ticketId string) (*TicketEditEntry, error) {
	row, err := loadByTicket(rail, db, ticketId)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	entry, err := toEntry(*row)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func DiscardTicketEdit(rail miso.Rail, db *gorm.DB, recordId string) error {
	if err := dbquery.NewQuery(rail, db).
		Table(TableTicketEdit).
		Eq("record_id", recordId).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to discard ticket edit %s", recordId)
	}
	return nil
}

func Sweep(rail miso.Rail, db *gorm.DB, nowMillis int64) error {
	cutoff := nowMillis - RetentionMillis
	if err := dbquery.NewQuery(rail, db).
		Table(TableNewTicketEdit).
		Where("edited_at < ?", cutoff).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to delete expired new ticket edits")
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableTicketEdit).
		Where("edited_at < ?", cutoff).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to delete expired ticket edits")
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableTicketEdit).
		Where("ticket_record_id NOT IN (SELECT record_id FROM "+ticket.TableTicket+" WHERE deleted = ? AND status IN ?)",
			false, []string{ticket.StatusDraft, ticket.StatusReady}).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to delete orphaned ticket edits")
	}
	return nil
}

func loadTicket(rail miso.Rail, db *gorm.DB, recordId string) (ticket.Ticket, error) {
	var t ticket.Ticket
	n, err := dbquery.NewQuery(rail, db).Table(ticket.TableTicket).Eq("record_id", recordId).Scan(&t)
	if err != nil {
		return ticket.Ticket{}, errs.Wrapf(err, "failed to load ticket %s", recordId)
	}
	if n < 1 {
		return ticket.Ticket{}, errs.NewErrfCode(ticket.ErrCodeTicketNotFound, "Ticket %s not found", recordId)
	}
	return t, nil
}

func loadByTicket(rail miso.Rail, db *gorm.DB, ticketId string) (*ticketEdit, error) {
	var row ticketEdit
	n, err := dbquery.NewQuery(rail, db).Table(TableTicketEdit).Eq("ticket_record_id", ticketId).Scan(&row)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load ticket edit for ticket %s", ticketId)
	}
	if n < 1 {
		return nil, nil
	}
	return &row, nil
}

func loadByRecordId(rail miso.Rail, db *gorm.DB, recordId string) (*ticketEdit, error) {
	var row ticketEdit
	n, err := dbquery.NewQuery(rail, db).Table(TableTicketEdit).Eq("record_id", recordId).Scan(&row)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load ticket edit %s", recordId)
	}
	if n < 1 {
		return nil, nil
	}
	return &row, nil
}

func loadNewByRecordId(rail miso.Rail, db *gorm.DB, recordId string) (*newTicketEdit, error) {
	var row newTicketEdit
	n, err := dbquery.NewQuery(rail, db).Table(TableNewTicketEdit).Eq("record_id", recordId).Scan(&row)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to load new ticket edit %s", recordId)
	}
	if n < 1 {
		return nil, nil
	}
	return &row, nil
}

func toEntry(row ticketEdit) (TicketEditEntry, error) {
	var payload ticketEditPayload
	if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		return TicketEditEntry{}, errs.Wrapf(err, "failed to decode ticket edit payload %s", row.RecordId)
	}
	return TicketEditEntry{
		RecordId:    row.RecordId,
		TicketId:    row.TicketRecordId,
		Title:       payload.Title,
		Home:        payload.Home,
		Description: payload.Description,
		EditedAt:    row.EditedAt,
	}, nil
}

func ticketEditEntryFromFields(row ticketEdit, title, home, description string) TicketEditEntry {
	return TicketEditEntry{
		RecordId:    row.RecordId,
		TicketId:    row.TicketRecordId,
		Title:       title,
		Home:        home,
		Description: description,
		EditedAt:    row.EditedAt,
	}
}

func newToEntry(row newTicketEdit) (NewTicketEditEntry, error) {
	var payload newTicketEditPayload
	if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		return NewTicketEditEntry{}, errs.Wrapf(err, "failed to decode new ticket edit payload %s", row.RecordId)
	}
	return NewTicketEditEntry{
		RecordId:    row.RecordId,
		Title:       payload.Title,
		Home:        payload.Home,
		Description: payload.Description,
		Status:      payload.Status,
		EditedAt:    row.EditedAt,
	}, nil
}

func newTicketEditEntryFromFields(row newTicketEdit, title, home, description, status string) NewTicketEditEntry {
	return NewTicketEditEntry{
		RecordId:    row.RecordId,
		Title:       title,
		Home:        home,
		Description: description,
		Status:      status,
		EditedAt:    row.EditedAt,
	}
}

func validateNewTicketEdit(recordId, title, home, description, status string) error {
	if err := validateRecordId(recordId); err != nil {
		return err
	}
	if title == "" {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Title is required")
	}
	if description == "" {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Description is required")
	}
	if err := validateTitleHomeLengths(title, home); err != nil {
		return err
	}
	if !creatableStatus(status) {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Status %q is not creatable", status)
	}
	return nil
}

func creatableStatus(status string) bool {
	for _, s := range ticket.Statuses() {
		if s.Value == status {
			return s.Creatable
		}
	}
	return false
}

func validateRecordId(recordId string) error {
	if len(recordId) != RecordIdLen || recordId[0] != recordIdPrefix {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, recordIdFormatMsg, RecordIdLen)
	}
	for i := 1; i < len(recordId); i++ {
		if strings.IndexByte(recordIdAlphabet, recordId[i]) < 0 {
			return errs.NewErrfCode(ticket.ErrCodeValidationFailed, recordIdFormatMsg, RecordIdLen)
		}
	}
	return nil
}

func validateTitleHomeLengths(title, home string) error {
	if utf8.RuneCountInString(title) > ticket.MaxTitleLen {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Title must be at most %d characters", ticket.MaxTitleLen)
	}
	if utf8.RuneCountInString(home) > ticket.MaxHomeLen {
		return errs.NewErrfCode(ticket.ErrCodeValidationFailed, "Home must be at most %d characters", ticket.MaxHomeLen)
	}
	return nil
}

func validateTicketEdit(recordId, title, home string) error {
	if err := validateRecordId(recordId); err != nil {
		return err
	}
	return validateTitleHomeLengths(title, home)
}
