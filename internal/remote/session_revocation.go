package remote

import "sync"

type revocationSubscriber struct {
	sessionID string
	done      chan struct{}
}

var revocationSubscribers = struct {
	mu          sync.Mutex
	subscribers map[*revocationSubscriber]struct{}
}{subscribers: make(map[*revocationSubscriber]struct{})}

func SubscribeSessionRevocation(sessionID string) (<-chan struct{}, func()) {
	sub := &revocationSubscriber{sessionID: sessionID, done: make(chan struct{})}
	revocationSubscribers.mu.Lock()
	revocationSubscribers.subscribers[sub] = struct{}{}
	revocationSubscribers.mu.Unlock()
	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			revocationSubscribers.mu.Lock()
			delete(revocationSubscribers.subscribers, sub)
			revocationSubscribers.mu.Unlock()
		})
	}
	return sub.done, unsubscribe
}

func notifySessionRevoked(sessionID string, all bool) {
	revocationSubscribers.mu.Lock()
	defer revocationSubscribers.mu.Unlock()
	for sub := range revocationSubscribers.subscribers {
		if all || sub.sessionID == sessionID {
			delete(revocationSubscribers.subscribers, sub)
			close(sub.done)
		}
	}
}
