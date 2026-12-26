package realtime

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

// StatusEvent is broadcast to connected public status page clients whenever a server probe or transition occurs.
type StatusEvent struct {
	Type     string `json:"type"`
	ServerID string `json:"server_id"`
	Status   string `json:"status"`
}

// StatusHub manages public status page WebSocket subscribers.
type StatusHub struct {
	mu          sync.RWMutex
	subscribers map[chan StatusEvent]struct{}
}

// DefaultStatusHub is the shared singleton hub for live status updates.
var DefaultStatusHub = &StatusHub{
	subscribers: make(map[chan StatusEvent]struct{}),
}

// Subscribe registers a listener channel for status updates.
func (h *StatusHub) Subscribe() chan StatusEvent {
	ch := make(chan StatusEvent, 32)
	h.mu.Lock()
	h.subscribers[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

// Unsubscribe removes and closes a listener channel.
func (h *StatusHub) Unsubscribe(ch chan StatusEvent) {
	h.mu.Lock()
	if _, ok := h.subscribers[ch]; ok {
		delete(h.subscribers, ch)
		close(ch)
	}
	h.mu.Unlock()
}

// Broadcast notifies all connected frontend clients of a status update.
func (h *StatusHub) Broadcast(serverID, status string) {
	ev := StatusEvent{
		Type:     "status_update",
		ServerID: serverID,
		Status:   status,
	}
	h.mu.RLock()
	for ch := range h.subscribers {
		select {
		case ch <- ev:
		default:
		}
	}
	h.mu.RUnlock()
}

// StatusWebSocketHandler streams realtime status_update events to frontend subscribers.
func StatusWebSocketHandler() fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		ch := DefaultStatusHub.Subscribe()
		defer DefaultStatusHub.Unsubscribe(ch)

		done := make(chan struct{})
		go func() {
			defer close(done)
			for {
				if _, _, err := c.ReadMessage(); err != nil {
					return
				}
			}
		}()

		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-done:
				return
			case ev, ok := <-ch:
				if !ok {
					return
				}
				payload, err := json.Marshal(ev)
				if err != nil {
					continue
				}
				if err := c.WriteMessage(websocket.TextMessage, payload); err != nil {
					return
				}
			case <-ticker.C:
				if err := c.WriteMessage(websocket.PingMessage, []byte("ping")); err != nil {
					return
				}
			}
		}
	})
}
