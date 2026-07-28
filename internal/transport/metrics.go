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

package transport

import (
	"sync/atomic"
)

// stats holds internal counters for monitoring
type stats struct {
	// Performance metrics
	receivedEvents   atomic.Uint64
	sentEvents       atomic.Uint64
	bytesReceived    atomic.Uint64
	bytesSent        atomic.Uint64
	sendQueueSize    atomic.Uint64
	receiveQueueSize atomic.Uint64

	// Stability metrics
	memoryAllocErrors atomic.Uint64
	fallbackWrites    atomic.Uint64
	fallbackReads     atomic.Uint64
	connectionErrors  atomic.Uint64
	queueOverflows    atomic.Uint64
	activeStreams     atomic.Uint64
	hotRestartSuccess atomic.Uint64
	hotRestartFailure atomic.Uint64

	// Memory metrics
	totalCapacity atomic.Uint64
	currentUsage  atomic.Uint64
}

// newStats creates a new stats instance with zero-initialized counters
func newStats() *stats {
	return &stats{}
}

// incrementReceivedEvents atomically increments the received events counter
func (s *stats) incrementReceivedEvents() {
	s.receivedEvents.Add(1)
}

// incrementSentEvents atomically increments the sent events counter
func (s *stats) incrementSentEvents() {
	s.sentEvents.Add(1)
}

// addBytesReceived atomically adds to the bytes received counter
func (s *stats) addBytesReceived(n uint64) {
	s.bytesReceived.Add(n)
}

// addBytesSent atomically adds to the bytes sent counter
func (s *stats) addBytesSent(n uint64) {
	s.bytesSent.Add(n)
}

// setSendQueueSize atomically sets the send queue size
func (s *stats) setSendQueueSize(n uint64) {
	s.sendQueueSize.Store(n)
}

// setReceiveQueueSize atomically sets the receive queue size
func (s *stats) setReceiveQueueSize(n uint64) {
	s.receiveQueueSize.Store(n)
}

// incrementMemoryAllocErrors atomically increments the memory allocation errors counter
func (s *stats) incrementMemoryAllocErrors() {
	s.memoryAllocErrors.Add(1)
}

// incrementFallbackWrites atomically increments the fallback writes counter
func (s *stats) incrementFallbackWrites() {
	s.fallbackWrites.Add(1)
}

// incrementFallbackReads atomically increments the fallback reads counter
func (s *stats) incrementFallbackReads() {
	s.fallbackReads.Add(1)
}

// incrementConnectionErrors atomically increments the connection errors counter
func (s *stats) incrementConnectionErrors() {
	s.connectionErrors.Add(1)
}

// incrementQueueOverflows atomically increments the queue overflows counter
func (s *stats) incrementQueueOverflows() {
	s.queueOverflows.Add(1)
}

// setActiveStreams atomically sets the active streams count
func (s *stats) setActiveStreams(n uint64) {
	s.activeStreams.Store(n)
}

// incrementHotRestartSuccess atomically increments the hot restart success counter
func (s *stats) incrementHotRestartSuccess() {
	s.hotRestartSuccess.Add(1)
}

// incrementHotRestartFailure atomically increments the hot restart failure counter
func (s *stats) incrementHotRestartFailure() {
	s.hotRestartFailure.Add(1)
}

// setTotalCapacity atomically sets the total memory capacity
func (s *stats) setTotalCapacity(n uint64) {
	s.totalCapacity.Store(n)
}

// setCurrentUsage atomically sets the current memory usage
func (s *stats) setCurrentUsage(n uint64) {
	s.currentUsage.Store(n)
}
