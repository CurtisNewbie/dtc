package ticket

import "sync"

const (
	EventTicketsChanged          = "tickets-changed"
	EventAgentAttachmentsChanged = "agent-attachments-changed"
)

type AgentAttachmentsChanged struct {
	TicketIds []string `json:"ticketIds"`
}

var ticketChanges = &changeHub{subscribers: make(map[chan struct{}]struct{})}

var agentAttachmentChanges = newAgentChangeHub()

var agentAttachmentStateChanges = newAgentChangeHub()

type agentChangeHub struct {
	mu          sync.Mutex
	subscribers map[chan []string]struct{}
}

func newAgentChangeHub() *agentChangeHub {
	return &agentChangeHub{subscribers: make(map[chan []string]struct{})}
}

func (h *agentChangeHub) subscribe() (<-chan []string, func()) {
	ch := make(chan []string, 16)
	h.mu.Lock()
	h.subscribers[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, ok := h.subscribers[ch]; ok {
			delete(h.subscribers, ch)
			close(ch)
		}
	}
}

func (h *agentChangeHub) notify(ticketIds []string) {
	ids := make([]string, 0, len(ticketIds))
	seen := make(map[string]struct{}, len(ticketIds))
	for _, id := range ticketIds {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subscribers {
		copyIds := append([]string(nil), ids...)
		select {
		case ch <- copyIds:
		default:
		}
	}
}

func SubscribeAgentAttachmentChanges() (<-chan []string, func()) {
	return agentAttachmentChanges.subscribe()
}

func SubscribeAgentAttachmentStateChanges() (<-chan []string, func()) {
	return agentAttachmentStateChanges.subscribe()
}

func NotifyAgentAttachmentsChanged(ticketIds []string) {
	agentAttachmentChanges.notify(ticketIds)
}

func NotifyAgentAttachmentStateChanges(ticketIds []string) {
	agentAttachmentStateChanges.notify(ticketIds)
}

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
