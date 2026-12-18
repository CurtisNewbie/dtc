package spawn

import (
	"context"
	"sync"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const CheckInterval = 3 * time.Second

type Checker struct {
	mu      sync.RWMutex
	checkMu sync.Mutex
	states  map[string]bool
}

func NewChecker() *Checker {
	return &Checker{states: make(map[string]bool)}
}

func (c *Checker) Running(spawnId string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.states[spawnId]
}

func (c *Checker) Check(rail miso.Rail, db *gorm.DB, launcher Launcher) error {
	c.checkMu.Lock()
	defer c.checkMu.Unlock()

	attached, err := ticket.ListAttachedAgents(rail, db)
	if err != nil {
		return err
	}
	next := make(map[string]bool, len(attached))
	if len(attached) > 0 {
		tmuxPath, err := launcher.ResolveBinary("tmux")
		if err != nil {
			rail.Warnf("Agent Attachment checker could not resolve tmux: %v", err)
		} else {
			windows, listErr := launcher.ListWindows(tmuxPath)
			if listErr != nil {
				rail.Warnf("Agent Attachment checker could not list tmux windows: %v", listErr)
			} else {
				live := liveWindowKeys(windows)
				for _, agent := range attached {
					next[agent.RecordId] = live[windowKey(agent.TmuxSession, agent.TmuxWindowId)]
				}
			}
		}
	}

	c.mu.Lock()
	previous := c.states
	c.states = next
	changedIds := make([]string, 0)
	for _, agent := range attached {
		running := next[agent.RecordId]
		wasRunning := previous[agent.RecordId]
		if running != wasRunning {
			changedIds = append(changedIds, agent.TicketIds...)
		}
	}
	c.mu.Unlock()

	if len(changedIds) > 0 {
		ticket.NotifyAgentAttachmentStateChanges(changedIds)
	}
	return nil
}

func (c *Checker) MarkStopped(rail miso.Rail, db *gorm.DB, spawnId string) error {
	c.checkMu.Lock()
	c.mu.Lock()
	wasRunning := c.states[spawnId]
	if wasRunning {
		c.states[spawnId] = false
	}
	c.mu.Unlock()
	c.checkMu.Unlock()
	if !wasRunning {
		return nil
	}
	ticketIds, err := ticket.AgentSpawnTicketIds(rail, db, spawnId)
	if err != nil {
		return err
	}
	ticket.NotifyAgentAttachmentStateChanges(ticketIds)
	return nil
}

func (c *Checker) Start(rail miso.Rail, db *gorm.DB, launcher Launcher) func() {
	ctx, cancel := context.WithCancel(context.Background())
	changes, unsubscribe := ticket.SubscribeAgentAttachmentChanges()
	if err := c.Check(rail, db, launcher); err != nil {
		rail.Warnf("Agent Attachment startup check failed: %v", err)
	}
	go func() {
		defer unsubscribe()
		ticker := time.NewTicker(CheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-changes:
				if !ok {
					return
				}
				if err := c.Check(rail, db, launcher); err != nil {
					rail.Warnf("Agent Attachment check failed: %v", err)
				}
			case <-ticker.C:
				if err := c.Check(rail, db, launcher); err != nil {
					rail.Warnf("Agent Attachment check failed: %v", err)
				}
			}
		}
	}()
	return cancel
}

func windowKey(session, windowId string) string {
	return session + "\x00" + windowId
}

func liveWindowKeys(windows []AgentWindow) map[string]bool {
	live := make(map[string]bool, len(windows))
	for _, window := range windows {
		if window.Dead {
			continue
		}
		live[windowKey(window.Session, window.WindowId)] = true
	}
	return live
}
