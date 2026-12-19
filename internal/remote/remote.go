package remote

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

const (
	TableRemoteSession = "remote_session"

	SessionCookieName = "ticketbox_remote_session"
	SessionTTLMillis  = int64(24 * 60 * 60 * 1000)
	LinkTTLMillis     = int64(2 * 60 * 1000)

	ErrCodeValidationFailed  = "VALIDATION_FAILED"
	ErrCodeLocalOnly         = "LOCAL_ONLY"
	ErrCodeRemoteUnavailable = "REMOTE_UNAVAILABLE"
	ErrCodeLinkNotFound      = "REMOTE_LINK_NOT_FOUND"
	ErrCodeSessionNotFound   = "REMOTE_SESSION_NOT_FOUND"
	ErrCodeOriginNotAllowed  = "ORIGIN_NOT_ALLOWED"
)

type RemoteSession struct {
	ID         string `json:"id" gorm:"primaryKey;not null;type:text"`
	TokenHash  string `json:"-" gorm:"not null;uniqueIndex;type:text"`
	CreatedAt  int64  `json:"createdAt" gorm:"not null"`
	ExpiresAt  int64  `json:"expiresAt" gorm:"not null"`
	LastSeenAt int64  `json:"lastSeenAt" gorm:"not null"`
	UserAgent  string `json:"userAgent" gorm:"not null;default:'';type:text"`
	RemoteAddr string `json:"remoteAddr" gorm:"not null;default:'';type:text"`
}

func (RemoteSession) TableName() string {
	return TableRemoteSession
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&RemoteSession{}, &RemoteSetting{}); err != nil {
		return errs.Wrapf(err, "failed to migrate remote access tables")
	}
	return nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", errs.Wrapf(err, "failed to generate random token")
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func pruneExpired(rail miso.Rail, db *gorm.DB, nowMillis int64) error {
	if err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSession).
		Where("expires_at <= ?", nowMillis).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to prune expired Remote Sessions")
	}
	return nil
}

func findSessionByToken(rail miso.Rail, db *gorm.DB, token string) (RemoteSession, bool, error) {
	if strings.TrimSpace(token) == "" {
		return RemoteSession{}, false, nil
	}
	var row RemoteSession
	found, err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSession).
		Eq("token_hash", HashToken(token)).
		Limit(1).
		ScanAny(&row)
	if err != nil {
		return RemoteSession{}, false, errs.Wrapf(err, "failed to load Remote Session")
	}
	return row, found, nil
}

func deleteExpiredSession(rail miso.Rail, db *gorm.DB, id string) error {
	if err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSession).
		Eq("id", id).
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to delete expired Remote Session")
	}
	return nil
}

func validateSession(rail miso.Rail, db *gorm.DB, token string, nowMillis int64) (RemoteSession, bool, error) {
	row, found, err := findSessionByToken(rail, db, token)
	if err != nil || !found {
		return RemoteSession{}, false, err
	}
	if row.ExpiresAt <= nowMillis {
		if err := deleteExpiredSession(rail, db, row.ID); err != nil {
			return RemoteSession{}, false, err
		}
		return RemoteSession{}, false, nil
	}
	if err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSession).
		Eq("id", row.ID).
		Set("last_seen_at", nowMillis).
		UpdateAny(); err != nil {
		return RemoteSession{}, false, errs.Wrapf(err, "failed to update Remote Session last seen time")
	}
	row.LastSeenAt = nowMillis
	return row, true, nil
}

// Authenticate validates a Remote Session cookie token against the database without a cache.
func Authenticate(rail miso.Rail, db *gorm.DB, token string, nowMillis int64) (RemoteSession, bool, error) {
	return validateSession(rail, db, token, nowMillis)
}

func ListSessions(rail miso.Rail, db *gorm.DB, nowMillis int64) ([]RemoteSession, error) {
	if err := pruneExpired(rail, db, nowMillis); err != nil {
		return nil, err
	}
	rows := make([]RemoteSession, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSession).
		Where("expires_at > ?", nowMillis).
		Order("created_at DESC, id DESC").
		Scan(&rows); err != nil {
		return nil, errs.Wrapf(err, "failed to list Remote Sessions")
	}
	return rows, nil
}

func revokeSessionByID(rail miso.Rail, db *gorm.DB, id string) (int64, error) {
	affected, err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSession).
		Eq("id", id).
		Delete()
	if err != nil {
		return 0, errs.Wrapf(err, "failed to revoke Remote Session %s", id)
	}
	return affected, nil
}

func RevokeSession(rail miso.Rail, db *gorm.DB, id string) (bool, error) {
	affected, err := revokeSessionByID(rail, db, id)
	if err != nil {
		return false, err
	}
	if affected > 0 {
		notifySessionRevoked(id, false)
	}
	return affected > 0, nil
}

func RevokeAllSessions(rail miso.Rail, db *gorm.DB) error {
	if err := dbquery.NewQuery(rail, db).
		Table(TableRemoteSession).
		Where("1 = 1").
		DeleteAny(); err != nil {
		return errs.Wrapf(err, "failed to revoke Remote Sessions")
	}
	notifySessionRevoked("", true)
	return nil
}

func RevokeSessionByToken(rail miso.Rail, db *gorm.DB, token string) (bool, error) {
	row, found, err := findSessionByToken(rail, db, token)
	if err != nil || !found {
		return false, err
	}
	return RevokeSession(rail, db, row.ID)
}

func SessionActive(rail miso.Rail, db *gorm.DB, token string, nowMillis int64) (bool, error) {
	row, found, err := findSessionByToken(rail, db, token)
	if err != nil || !found {
		return false, err
	}
	if row.ExpiresAt <= nowMillis {
		if err := deleteExpiredSession(rail, db, row.ID); err != nil {
			return false, err
		}
		return false, nil
	}
	return true, nil
}

func insertSession(rail miso.Rail, db *gorm.DB, nowMillis int64, userAgent string, remoteAddr string) (RemoteSession, string, error) {
	token, err := randomToken()
	if err != nil {
		return RemoteSession{}, "", err
	}
	row := RemoteSession{
		ID:         idutil.New(),
		TokenHash:  HashToken(token),
		CreatedAt:  nowMillis,
		ExpiresAt:  nowMillis + SessionTTLMillis,
		LastSeenAt: nowMillis,
		UserAgent:  userAgent,
		RemoteAddr: remoteAddr,
	}
	if _, err := dbquery.NewQuery(rail, db).Table(TableRemoteSession).Create(&row); err != nil {
		return RemoteSession{}, "", errs.Wrapf(err, "failed to create Remote Session")
	}
	return row, token, nil
}
