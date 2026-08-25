package observability

import (
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	mu             sync.RWMutex
	Requests       uint64                   `json:"requests"`
	Failures       uint64                   `json:"failures"`
	BatchesCreated uint64                   `json:"batches_created"`
	Cuppings       uint64                   `json:"cuppings"`
	Decisions      uint64                   `json:"decisions"`
	Latency        map[string]time.Duration `json:"-"`
	Counts         map[string]uint64        `json:"-"` // per-path 命中次数，average latency 的真正分母
}

func NewMetrics() *Metrics {
	return &Metrics{Latency: map[string]time.Duration{}, Counts: map[string]uint64{}}
}

func (m *Metrics) Request(path string, elapsed time.Duration, failed bool) {
	path = normalizePath(path)
	atomic.AddUint64(&m.Requests, 1)
	if failed {
		atomic.AddUint64(&m.Failures, 1)
	}
	m.mu.Lock()
	m.Latency[path] += elapsed
	m.Counts[path]++
	m.mu.Unlock()
}

func normalizePath(path string) string {
	if path == "" {
		return "<unknown>"
	}
	return path
}

func (m *Metrics) Count(kind string) {
	switch kind {
	case "batch":
		atomic.AddUint64(&m.BatchesCreated, 1)
	case "cupping":
		atomic.AddUint64(&m.Cuppings, 1)
	case "decision":
		atomic.AddUint64(&m.Decisions, 1)
	}
}

func (m *Metrics) Snapshot() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	latency := map[string]float64{}
	counts := map[string]uint64{}
	for path, value := range m.Latency {
		latency[path] = value.Seconds()
		counts[path] = m.Counts[path]
	}
	return map[string]any{"requests": atomic.LoadUint64(&m.Requests), "failures": atomic.LoadUint64(&m.Failures), "batches_created": atomic.LoadUint64(&m.BatchesCreated), "cuppings": atomic.LoadUint64(&m.Cuppings), "decisions": atomic.LoadUint64(&m.Decisions), "latency_seconds": latency, "latency_counts": counts}
}

func (m *Metrics) FailureRate() float64 {
	requests := atomic.LoadUint64(&m.Requests)
	if requests == 0 {
		return 0
	}
	return float64(atomic.LoadUint64(&m.Failures)) / float64(requests)
}

// AverageLatency 返回单个接口的平均耗时。
// 分母是该接口自己的命中次数 m.Counts[path]，而非全站请求数 m.Requests，
// 否则低频接口会被全站流量摊薄到趋近 0，排行失去参考价值。
func (m *Metrics) AverageLatency(path string) time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := m.Counts[path]
	if count == 0 {
		return 0
	}
	return m.Latency[path] / time.Duration(count)
}

func (m *Metrics) EndpointReport() []map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]map[string]any, 0, len(m.Latency))
	for path, latency := range m.Latency {
		count := m.Counts[path]
		var average time.Duration
		if count > 0 {
			average = latency / time.Duration(count)
		}
		result = append(result, map[string]any{
			"path":               path,
			"requests":           count,
			"total_latency_ms":   latency.Milliseconds(),
			"average_latency_ms": average.Milliseconds(),
		})
	}
	return result
}

func (m *Metrics) Health() map[string]any {
	return map[string]any{
		"failure_rate": m.FailureRate(),
		"requests":     atomic.LoadUint64(&m.Requests),
		"endpoints":    m.EndpointReport(),
	}
}

func (m *Metrics) Reset() {
	atomic.StoreUint64(&m.Requests, 0)
	atomic.StoreUint64(&m.Failures, 0)
	atomic.StoreUint64(&m.BatchesCreated, 0)
	atomic.StoreUint64(&m.Cuppings, 0)
	atomic.StoreUint64(&m.Decisions, 0)
	m.mu.Lock()
	m.Latency = map[string]time.Duration{}
	m.Counts = map[string]uint64{}
	m.mu.Unlock()
}
