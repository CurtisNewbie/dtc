package remote

import "sync"

const EventLinkUsed = "remote-link-used"

type linkUsedHubType struct {
	mu          sync.Mutex
	subscribers map[chan struct{}]struct{}
}

var linkUsedHub = &linkUsedHubType{subscribers: make(map[chan struct{}]struct{})}

func SubscribeLinkUsed() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	linkUsedHub.mu.Lock()
	linkUsedHub.subscribers[ch] = struct{}{}
	linkUsedHub.mu.Unlock()
	return ch, func() {
		linkUsedHub.mu.Lock()
		defer linkUsedHub.mu.Unlock()
		if _, ok := linkUsedHub.subscribers[ch]; ok {
			delete(linkUsedHub.subscribers, ch)
			close(ch)
		}
	}
}

func notifyLinkUsed() {
	linkUsedHub.mu.Lock()
	defer linkUsedHub.mu.Unlock()
	for ch := range linkUsedHub.subscribers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
