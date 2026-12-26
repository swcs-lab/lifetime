package realtime

import "sync"

// ClientHub broadcasts target-list refresh signals to connected SSE client agents keyed by apiKeyID.
type ClientHub struct {
	mu   sync.RWMutex
	subs map[string]map[chan struct{}]struct{}
}

// DefaultClientHub is the shared singleton hub for client SSE streams.
var DefaultClientHub = &ClientHub{
	subs: make(map[string]map[chan struct{}]struct{}),
}

// Subscribe registers a notification channel for apiKeyID.
func (h *ClientHub) Subscribe(apiKeyID string) chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[apiKeyID] == nil {
		h.subs[apiKeyID] = make(map[chan struct{}]struct{})
	}
	h.subs[apiKeyID][ch] = struct{}{}
	return ch
}

// Unsubscribe removes a notification channel for apiKeyID.
func (h *ClientHub) Unsubscribe(apiKeyID string, ch chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.subs[apiKeyID]; ok {
		delete(set, ch)
		if len(set) == 0 {
			delete(h.subs, apiKeyID)
		}
	}
	close(ch)
}

// Notify triggers an immediate SSE target sync for all clients using apiKeyID (or all if empty).
func (h *ClientHub) Notify(apiKeyID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if apiKeyID == "" {
		for _, set := range h.subs {
			for ch := range set {
				select {
				case ch <- struct{}{}:
				default:
				}
			}
		}
		return
	}

	if set, ok := h.subs[apiKeyID]; ok {
		for ch := range set {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
}
