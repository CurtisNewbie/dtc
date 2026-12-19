package remote

import (
	"crypto/subtle"
	"sync"

	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

type IssuedLink struct {
	URL       string `json:"url"`
	ExpiresAt int64  `json:"expiresAt"`
}

type activeLink struct {
	tokenHash string
	token     string
	origin    string
	expiresAt int64
}

func (l *activeLink) url() string {
	return l.origin + "/remote/connect?token=" + l.token
}

type LinkStore struct {
	mu     sync.Mutex
	active *activeLink
}

func NewLinkStore() *LinkStore {
	return &LinkStore{}
}

func (s *LinkStore) Clear() {
	s.mu.Lock()
	s.active = nil
	s.mu.Unlock()
}

func (s *LinkStore) Issue(origin string, nowMillis int64) (IssuedLink, error) {
	token, err := randomToken()
	if err != nil {
		return IssuedLink{}, err
	}
	link := &activeLink{
		tokenHash: HashToken(token),
		token:     token,
		origin:    origin,
		expiresAt: nowMillis + LinkTTLMillis,
	}
	s.mu.Lock()
	s.active = link
	s.mu.Unlock()
	return IssuedLink{URL: link.url(), ExpiresAt: link.expiresAt}, nil
}

func (s *LinkStore) CurrentURL(nowMillis int64) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return "", false
	}
	if nowMillis >= s.active.expiresAt {
		s.active = nil
		return "", false
	}
	return s.active.url(), true
}

func (s *LinkStore) Exchange(rail miso.Rail, db *gorm.DB, token string, nowMillis int64, userAgent string, remoteAddr string) (RemoteSession, string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return RemoteSession{}, "", false, nil
	}
	if nowMillis >= s.active.expiresAt {
		s.active = nil
		return RemoteSession{}, "", false, nil
	}
	tokenHash := HashToken(token)
	if subtle.ConstantTimeCompare([]byte(tokenHash), []byte(s.active.tokenHash)) != 1 {
		return RemoteSession{}, "", false, nil
	}
	session, sessionToken, err := insertSession(rail, db, nowMillis, userAgent, remoteAddr)
	if err != nil {
		return RemoteSession{}, "", false, err
	}
	s.active = nil
	notifyLinkUsed()
	return session, sessionToken, true, nil
}
