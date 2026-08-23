// Package metrics 提供轻量计数器，供 HTTP 层埋点。
package metrics

import (
	"sync"
	"time"
)

// Metrics 统计请求次数与错误次数。
type Metrics struct {
	mu        sync.Mutex
	total     int
	errors    int
	startedAt time.Time
}

// New 构造指标器。
func New() *Metrics { return &Metrics{startedAt: time.Now()} }

// Inc 记录一次请求；err 非空时同时计入错误。
func (m *Metrics) Inc(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.total++
	if err != nil {
		m.errors++
	}
}

// Snapshot 返回当前统计快照。
func (m *Metrics) Snapshot() (total, errors int, uptime time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.total, m.errors, time.Since(m.startedAt)
}
