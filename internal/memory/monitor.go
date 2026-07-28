/*
 * Copyright 2025 SREDiag Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package memory

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/srediag/plugin-shm/pkg/common"
)

// monitorStats holds monitoring statistics
type monitorStats struct {
	allocCount   uint64
	freeCount    uint64
	bytesAlloc   uint64
	bytesFree    uint64
	lastAlloc    time.Time
	lastFree     time.Time
	pressureHigh uint64
}

// defaultMonitor implements memory monitoring
type defaultMonitor struct {
	logger  common.Logger
	stats   monitorStats
	metrics struct {
		allocTotal     prometheus.Counter
		freeTotal      prometheus.Counter
		bytesUsed      prometheus.Gauge
		pressureRatio  prometheus.Gauge
		pressureEvents prometheus.Counter
	}
	mu sync.RWMutex
}

// newDefaultMonitor creates a new monitor instance
func newDefaultMonitor(logger common.Logger, namespace string) *defaultMonitor {
	m := &defaultMonitor{
		logger: logger,
	}

	// Initialize Prometheus metrics
	m.metrics.allocTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: namespace,
		Name:      "memory_allocations_total",
		Help:      "Total number of memory allocations",
	})

	m.metrics.freeTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: namespace,
		Name:      "memory_frees_total",
		Help:      "Total number of memory frees",
	})

	m.metrics.bytesUsed = prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "memory_bytes_used",
		Help:      "Current memory usage in bytes",
	})

	m.metrics.pressureRatio = prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "memory_pressure_ratio",
		Help:      "Memory pressure ratio (0-1)",
	})

	m.metrics.pressureEvents = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: namespace,
		Name:      "memory_pressure_events_total",
		Help:      "Number of high memory pressure events",
	})

	// Register metrics
	prometheus.MustRegister(
		m.metrics.allocTotal,
		m.metrics.freeTotal,
		m.metrics.bytesUsed,
		m.metrics.pressureRatio,
		m.metrics.pressureEvents,
	)

	// Start memory pressure monitoring
	go m.monitorMemoryPressure()

	return m
}

func (m *defaultMonitor) OnBufferAlloc(size uint32) {
	atomic.AddUint64(&m.stats.allocCount, 1)
	atomic.AddUint64(&m.stats.bytesAlloc, uint64(size))
	m.mu.Lock()
	m.stats.lastAlloc = time.Now()
	m.mu.Unlock()

	m.metrics.allocTotal.Inc()
	m.metrics.bytesUsed.Add(float64(size))
}

func (m *defaultMonitor) OnBufferFree(size uint32) {
	atomic.AddUint64(&m.stats.freeCount, 1)
	atomic.AddUint64(&m.stats.bytesFree, uint64(size))
	m.mu.Lock()
	m.stats.lastFree = time.Now()
	m.mu.Unlock()

	m.metrics.freeTotal.Inc()
	m.metrics.bytesUsed.Sub(float64(size))
}

func (m *defaultMonitor) OnMemoryPressure(used, total uint64) {
	ratio := float64(used) / float64(total)
	m.metrics.pressureRatio.Set(ratio)

	// Consider high pressure when usage is above 90%
	if ratio > 0.9 {
		atomic.AddUint64(&m.stats.pressureHigh, 1)
		m.metrics.pressureEvents.Inc()
		m.logger.Warnf("High memory pressure detected: %.1f%% (%d/%d bytes)",
			ratio*100, used, total)
	}
}

// monitorMemoryPressure periodically checks system memory pressure
func (m *defaultMonitor) monitorMemoryPressure() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for range ticker.C {
		memInfo, err := mem.VirtualMemory()
		if err != nil {
			m.logger.Errorf("Failed to get memory info: %v", err)
			continue
		}

		used := memInfo.Used
		total := memInfo.Total
		m.OnMemoryPressure(used, total)
	}
}

// GetStats returns current monitoring statistics
func (m *defaultMonitor) GetStats() monitorStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := m.stats
	stats.allocCount = atomic.LoadUint64(&m.stats.allocCount)
	stats.freeCount = atomic.LoadUint64(&m.stats.freeCount)
	stats.bytesAlloc = atomic.LoadUint64(&m.stats.bytesAlloc)
	stats.bytesFree = atomic.LoadUint64(&m.stats.bytesFree)
	stats.pressureHigh = atomic.LoadUint64(&m.stats.pressureHigh)

	return stats
}
