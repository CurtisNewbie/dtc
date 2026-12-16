// Seam: ticket package change hub — subscribe/unsubscribe boundary and notifications.
package ticket

import (
	"testing"
	"time"
)

func TestTicketChangeSubscriptionReceivesUntilUnsubscribed(t *testing.T) {
	baseline := TicketChangeSubscriberCount()
	changes, unsubscribe := SubscribeTicketChanges()
	t.Cleanup(unsubscribe)
	if got := TicketChangeSubscriberCount(); got != baseline+1 {
		t.Fatalf("subscriber count after subscribe = %d, want %d", got, baseline+1)
	}

	notifyTicketChanged()
	select {
	case _, ok := <-changes:
		if !ok {
			t.Fatal("subscription channel closed before notification")
		}
	case <-time.After(time.Second):
		t.Fatal("subscription did not receive ticket change notification")
	}

	unsubscribe()
	if got := TicketChangeSubscriberCount(); got != baseline {
		t.Fatalf("subscriber count after unsubscribe = %d, want %d", got, baseline)
	}
	if _, ok := <-changes; ok {
		t.Fatal("subscription channel remained open after unsubscribe")
	}

	notifyTicketChanged()
	if _, ok := <-changes; ok {
		t.Fatal("unsubscribed channel received a notification")
	}
}
