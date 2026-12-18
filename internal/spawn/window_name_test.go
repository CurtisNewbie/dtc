// Seam: Spawn domain service — window naming through the launched tmux WindowRequest
// against a real temporary SQLite database and a recording launcher.
package spawn

import (
	"testing"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
)

func TestSpawnSingleWindowNameUsesHomeAndStoredTitle(t *testing.T) {
	rail, db, launcher, _ := setupBatchSpawn(t)
	tk := createReadyTicket(t, rail, db, "ticketbox", "fix login bug")

	res, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher)
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	const want = "ticketbox-fix login bug"
	if res.WindowName != want {
		t.Fatalf("windowName = %q, want %q", res.WindowName, want)
	}
	if len(launcher.windows) != 1 {
		t.Fatalf("windows = %d, want 1", len(launcher.windows))
	}
	if got := launcher.windows[0].WindowName; got != want {
		t.Fatalf("launched window name = %q, want %q", got, want)
	}
}

func TestSpawnSingleWindowNameCutsTitleAfter30Runes(t *testing.T) {
	cases := []struct {
		name  string
		title string
		want  string
	}{
		{
			name:  "exactly 30 runes unchanged",
			title: "fix login bug thirty runes ok!",
			want:  "ticketbox-fix login bug thirty runes ok!",
		},
		{
			name:  "over 30 runes cut with space and three dots",
			title: "修复登录问题，保留标点与空格 café — 这是超过三十个字符的标题",
			want:  "ticketbox-修复登录问题，保留标点与空格 café — 这是超过三十个字 ...",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _ := setupBatchSpawn(t)
			tk := createReadyTicket(t, rail, db, "ticketbox", c.title)

			res, err := Spawn(rail, db, Param{TicketIds: []string{tk.RecordId}, Agent: AgentOpencode}, launcher)
			if err != nil {
				t.Fatalf("spawn: %v", err)
			}
			if res.WindowName != c.want {
				t.Fatalf("windowName = %q, want %q", res.WindowName, c.want)
			}
			if len(launcher.windows) != 1 {
				t.Fatalf("windows = %d, want 1", len(launcher.windows))
			}
			if got := launcher.windows[0].WindowName; got != c.want {
				t.Fatalf("launched window name = %q, want %q", got, c.want)
			}
		})
	}
}

func TestSpawnBatchWindowNameListsShortIdsInRequestOrder(t *testing.T) {
	cases := []struct {
		name string
		pick func(first, second, third ticket.Entry) []string
		want func(first, second, third ticket.Entry) string
	}{
		{
			name: "two ids deduplicated and trimmed",
			pick: func(first, second, _ ticket.Entry) []string {
				return []string{" " + second.RecordId + " ", first.RecordId, second.RecordId}
			},
			want: func(first, second, _ ticket.Entry) string {
				return "ticketbox-" + second.RecordId[len(second.RecordId)-8:] + ", " + first.RecordId[len(first.RecordId)-8:]
			},
		},
		{
			name: "three ids keep request order",
			pick: func(first, second, third ticket.Entry) []string {
				return []string{second.RecordId, first.RecordId, third.RecordId, first.RecordId}
			},
			want: func(first, second, third ticket.Entry) string {
				return "ticketbox-" + second.RecordId[len(second.RecordId)-8:] + ", " +
					first.RecordId[len(first.RecordId)-8:] + ", " +
					third.RecordId[len(third.RecordId)-8:]
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rail, db, launcher, _ := setupBatchSpawn(t)
			first := createReadyTicket(t, rail, db, "ticketbox", "First title")
			second := createReadyTicket(t, rail, db, "ticketbox", "Second title")
			third := createReadyTicket(t, rail, db, "ticketbox", "Third title")
			want := c.want(first, second, third)

			res, err := Spawn(rail, db, Param{TicketIds: c.pick(first, second, third), Agent: AgentOpencode}, launcher)
			if err != nil {
				t.Fatalf("spawn: %v", err)
			}
			if res.WindowName != want {
				t.Fatalf("windowName = %q, want %q", res.WindowName, want)
			}
			if len(launcher.windows) != 1 {
				t.Fatalf("windows = %d, want 1", len(launcher.windows))
			}
			if got := launcher.windows[0].WindowName; got != want {
				t.Fatalf("launched window name = %q, want %q", got, want)
			}
		})
	}
}
