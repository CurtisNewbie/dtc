package ticket

import "sync"

const EventTicketsChanged = "tickets-changed"

var ticketChanges = &changeHub{subscribers: make(map[chan struct{}]struct{})}

type changeHub struct {
	mu          sync.Mutex
	subscribers map[chan struct{}]struct{}
}

func SubscribeTicketChanges() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	ticketChanges.mu.Lock()
	ticketChanges.subscribers[ch] = struct{}{}
	ticketChanges.mu.Unlock()
	return ch, func() {
		ticketChanges.mu.Lock()
		defer ticketChanges.mu.Unlock()
		if _, ok := ticketChanges.subscribers[ch]; ok {
			delete(ticketChanges.subscribers, ch)
			close(ch)
		}
	}
}

func TicketChangeSubscriberCount() int {
	ticketChanges.mu.Lock()
	defer ticketChanges.mu.Unlock()
	return len(ticketChanges.subscribers)
}

func notifyTicketChanged() {
	ticketChanges.mu.Lock()
	defer ticketChanges.mu.Unlock()
	for ch := range ticketChanges.subscribers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
