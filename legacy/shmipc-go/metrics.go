/*
 * Copyright 2023 CloudWeGo Authors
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

package shmipc_go

import (
	"sync/atomic"

	"github.com/srediag/plugin-shm/pkg/transport"
)

// LegacyMonitor provides backward compatibility with older monitoring implementations
type LegacyMonitor struct {
	stats *legacyStats
}

type legacyStats struct {
	allocShmErrorCount     atomic.Uint64
	fallbackWriteCount     atomic.Uint64
	fallbackReadCount      atomic.Uint64
	eventConnErrorCount    atomic.Uint64
	queueFullErrorCount    atomic.Uint64
	recvPollingEventCount  atomic.Uint64
	sendPollingEventCount  atomic.Uint64
	outFlowBytes           atomic.Uint64
	inFlowBytes            atomic.Uint64
	hotRestartSuccessCount atomic.Uint64
	hotRestartErrorCount   atomic.Uint64
}

// NewLegacyMonitor creates a new monitor instance that implements the legacy metrics
func NewLegacyMonitor() *LegacyMonitor {
	return &LegacyMonitor{
		stats: &legacyStats{},
	}
}

// OnEmitMetrics implements the Monitor interface with legacy metric mapping
func (m *LegacyMonitor) OnEmitMetrics(perf transport.Performance, stability transport.Stability, memory transport.Memory, session interface{}) {
	// Map new metrics to legacy counters
	m.stats.recvPollingEventCount.Store(perf.ReceivedEvents)
	m.stats.sendPollingEventCount.Store(perf.SentEvents)
	m.stats.outFlowBytes.Store(perf.BytesSent)
	m.stats.inFlowBytes.Store(perf.BytesReceived)
	m.stats.allocShmErrorCount.Store(stability.MemoryAllocationErrors)
	m.stats.fallbackWriteCount.Store(stability.FallbackWrites)
	m.stats.fallbackReadCount.Store(stability.FallbackReads)
	m.stats.eventConnErrorCount.Store(stability.ConnectionErrors)
	m.stats.queueFullErrorCount.Store(stability.QueueOverflows)
	m.stats.hotRestartSuccessCount.Store(stability.HotRestartSuccesses)
	m.stats.hotRestartErrorCount.Store(stability.HotRestartFailures)
}

// Flush implements the Monitor interface
func (m *LegacyMonitor) Flush() error {
	return nil
}

// GetStats returns the legacy stats structure
func (m *LegacyMonitor) GetStats() *legacyStats {
	return m.stats
}
