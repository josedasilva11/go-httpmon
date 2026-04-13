package monitor

import (
	"context"
	"sync"
	"time"

	"github.com/josedasilva11/go-httpmon/config"
)

// Monitor orchestrates concurrent health checks across multiple endpoints.
type Monitor struct {
	endpoints []config.ParsedEndpoint
	interval  time.Duration
	stats     map[string]*Stats
	lastState map[string]bool // true = was healthy
	mu        sync.Mutex
	round     int
	hasDown   bool // true if any endpoint is currently down
}

// New creates a Monitor for the given endpoints and check interval.
func New(endpoints []config.ParsedEndpoint, interval time.Duration) *Monitor {
	stats := make(map[string]*Stats, len(endpoints))
	lastState := make(map[string]bool, len(endpoints))
	for _, ep := range endpoints {
		stats[ep.URL] = &Stats{
			Name:        ep.Name,
			MinResponse: time.Hour, // will be overwritten on first check
		}
	}

	return &Monitor{
		endpoints: endpoints,
		interval:  interval,
		stats:     stats,
		lastState: lastState,
	}
}

// Run starts the monitoring loop. It blocks until the context is cancelled.
// On the first round it performs an immediate check, then waits for the interval.
func (m *Monitor) Run(ctx context.Context) {
	PrintHeader(len(m.endpoints), m.interval)

	// Perform the first check immediately.
	m.runRound()

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			m.PrintStats()
			return
		case <-ticker.C:
			m.runRound()
		}
	}
}

// runRound performs one round of concurrent health checks.
func (m *Monitor) runRound() {
	m.round++
	PrintRoundSeparator(m.round, time.Now())

	results := make([]Result, len(m.endpoints))
	var wg sync.WaitGroup

	for i, ep := range m.endpoints {
		wg.Add(1)
		go func(idx int, ep config.ParsedEndpoint) {
			defer wg.Done()
			results[idx] = Check(ep.Name, ep.URL, ep.Method, ep.Timeout, ep.ExpectStatus)
		}(i, ep)
	}

	wg.Wait()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.hasDown = false
	for _, r := range results {
		PrintResult(r)
		m.updateStats(r)
		m.checkStateChange(r)
		if !r.Healthy {
			m.hasDown = true
		}
	}
}

// updateStats records a result in the aggregate statistics.
func (m *Monitor) updateStats(r Result) {
	s, ok := m.stats[r.URL]
	if !ok {
		return
	}

	s.TotalChecks++
	s.TotalLatency += r.ResponseTime

	if r.Healthy {
		s.UpCount++
	} else {
		s.DownCount++
	}

	if r.ResponseTime < s.MinResponse {
		s.MinResponse = r.ResponseTime
	}
	if r.ResponseTime > s.MaxResponse {
		s.MaxResponse = r.ResponseTime
	}
}

// checkStateChange detects health state transitions and prints alerts.
func (m *Monitor) checkStateChange(r Result) {
	prevState, exists := m.lastState[r.URL]
	m.lastState[r.URL] = r.Healthy

	// Skip alert on the very first check (no prior state).
	if !exists {
		return
	}

	if prevState != r.Healthy {
		PrintStatusChange(StatusChange{
			Name:     r.Name,
			URL:      r.URL,
			WasUp:    prevState,
			IsUp:     r.Healthy,
			Duration: r.ResponseTime,
		})
	}
}

// PrintStats outputs the final summary.
func (m *Monitor) PrintStats() {
	m.mu.Lock()
	defer m.mu.Unlock()
	PrintSummary(m.stats)
}

// HasDown returns true if any endpoint was unhealthy in the last round.
func (m *Monitor) HasDown() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.hasDown
}
