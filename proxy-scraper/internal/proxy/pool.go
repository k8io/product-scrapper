package proxy

import (
	"sync"
	"time"
)

// Pool is an in-memory list of proxies that is safe for concurrent use.
// It gives out proxies in Round Robin order and skips proxies in cooldown.
// All state is lost on restart
type Pool struct {
	mu       sync.Mutex
	proxies  map[string]*Proxy
	order    []string
	cursor   int
	cooldown time.Duration
}

func NewPool(cooldown time.Duration) *Pool {
	return &Pool{
		proxies:  make(map[string]*Proxy),
		cooldown: cooldown,
	}
}

// Next returns the next proxy that is not in cooldown, in Round Robin order
func (p *Pool) Next() (Proxy, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	count := len(p.order)

	for range count {
		id := p.order[p.cursor]

		p.cursor = (p.cursor + 1) % count

		item := p.proxies[id]

		if !item.IsAvailable(now) {
			continue
		}

		item.LastUsedAt = now

		return *item, nil
	}

	return Proxy{}, ErrNoAvailableProxy
}

// ReportFailure puts the proxy into cooldown. A new report starts the
// cooldown again from now
func (p *Pool) ReportFailure(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	item, exists := p.proxies[id]
	if !exists {
		return ErrProxyNotFound
	}

	item.FailureCount++
	item.CooldownUntil = time.Now().Add(p.cooldown)

	return nil
}

// Replace sets a new list of proxies. Proxies that stay keep their state
// (including cooldown), new ones are added, and the rest are removed.
// An empty list is rejected, so a bad refresh does not clear the pool
func (p *Pool) Replace(addresses []string) error {
	if len(addresses) == 0 {
		return ErrEmptyProxyList
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	proxies := make(map[string]*Proxy, len(addresses))
	order := make([]string, 0, len(addresses))

	for _, address := range addresses {
		id := generateID(address)

		if _, exists := proxies[id]; exists {
			continue
		}

		// Keep the existing entry, so its cooldown and counters are not lost
		item, exists := p.proxies[id]
		if !exists {
			item = &Proxy{
				ID:      id,
				Address: address,
			}
		}

		proxies[id] = item
		order = append(order, id)
	}

	p.proxies = proxies
	p.order = order
	// The old position may not fit the new list, so start from the beginning
	p.cursor = 0

	return nil
}

func (p *Pool) Size() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.order)
}
