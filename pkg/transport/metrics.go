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

// Monitor defines the interface for metric collection and monitoring
type Monitor interface {
	// OnEmitMetrics emits metrics for a transport session
	OnEmitMetrics(perf Performance, stability Stability, memory Memory, session interface{})
	// Flush ensures all metrics are written to their destination
	Flush() error
}

// Performance captures performance-related metrics
type Performance struct {
	// ReceivedEvents counts synchronous events received
	ReceivedEvents uint64
	// SentEvents counts synchronous events sent
	SentEvents uint64
	// BytesReceived tracks total bytes received
	BytesReceived uint64
	// BytesSent tracks total bytes sent
	BytesSent uint64
	// SendQueueSize reports current send queue size
	SendQueueSize uint64
	// ReceiveQueueSize reports current receive queue size
	ReceiveQueueSize uint64
}

// Stability tracks reliability and stability metrics
type Stability struct {
	// MemoryAllocationErrors counts shared memory allocation failures
	MemoryAllocationErrors uint64
	// FallbackWrites counts fallbacks to standard transport
	FallbackWrites uint64
	// FallbackReads counts fallback read operations
	FallbackReads uint64
	// ConnectionErrors counts transport connection failures
	ConnectionErrors uint64
	// QueueOverflows counts queue capacity exceeded events
	QueueOverflows uint64
	// ActiveStreams reports current active stream count
	ActiveStreams uint64
	// HotRestartSuccesses counts successful hot restarts
	HotRestartSuccesses uint64
	// HotRestartFailures counts failed hot restart attempts
	HotRestartFailures uint64
}

// Memory provides shared memory usage metrics
type Memory struct {
	// TotalCapacity reports total shared memory capacity in bytes
	TotalCapacity uint64
	// CurrentUsage reports current shared memory usage in bytes
	CurrentUsage uint64
}
