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
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/v3/mem"
)

// Monitor interface for collecting memory metrics
type Monitor interface {
	// OnBufferAlloc is called when a buffer is allocated
	OnBufferAlloc(size uint32)
	// OnBufferFree is called when a buffer is freed
	OnBufferFree(size uint32)
	// OnMemoryPressure is called when memory pressure is detected
	OnMemoryPressure(used, total uint64)
}

// Config holds all configuration options for memory management
type Config struct {
	// Basic settings
	PathPrefix string // Base path for shared memory files
	TotalSize  uint32 // Total size of shared memory in bytes
	QueuePath  string // Path for queue files
	QueueCap   uint32 // Queue capacity (must be multiple of 8 on ARM)

	// Memory mapping
	MapType    MemMapType // Type of memory mapping to use
	LockMemory bool       // Whether to lock memory to prevent swapping

	// Buffer configuration
	BufferSizes []SizePercentPair // Buffer size distribution
	MinBufSize  uint32            // Minimum buffer size (default: 4KB)
	MaxBufSize  uint32            // Maximum buffer size (default: 128KB)

	// Timeouts
	WriteTimeout    time.Duration // Timeout for write operations
	InitTimeout     time.Duration // Timeout for initialization
	MonitorInterval time.Duration // Interval for monitoring checks

	// Monitoring and logging
	LogOutput     io.Writer // Output for logs (default: os.Stdout)
	EnableMetrics bool      // Enable Prometheus metrics
	Monitor       Monitor   // Custom monitoring interface

	// Advanced options
	PreallocateMemory bool   // Whether to pre-allocate all memory
	MemoryLimit       uint64 // Maximum memory usage (0 for no limit)
	NumaNode          int    // NUMA node to allocate memory on (-1 for any)
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		PathPrefix:      "/dev/shm/srediag",
		TotalSize:       DefaultSharedMemoryCapacity,
		QueuePath:       "/dev/shm/srediag_queue",
		QueueCap:        DefaultQueueCapacity,
		MapType:         MemMapTypeDevShmFile,
		LockMemory:      true,
		WriteTimeout:    10 * time.Second,
		InitTimeout:     time.Second,
		MonitorInterval: 30 * time.Second,
		LogOutput:       os.Stdout,
		EnableMetrics:   true,
		MinBufSize:      4 * KB,
		MaxBufSize:      128 * KB,
		BufferSizes: []SizePercentPair{
			{Size: 8*KB - 20, Percent: 50},   // 8KB buffers (20 bytes header)
			{Size: 32*KB - 20, Percent: 30},  // 32KB buffers (20 bytes header)
			{Size: 128*KB - 20, Percent: 20}, // 128KB buffers (20 bytes header)
		},
		NumaNode: -1,
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Check system requirements
	if err := ValidateSystemRequirements(); err != nil {
		return fmt.Errorf("system requirements not met: %w", err)
	}

	// Check memory sizes
	if c.TotalSize < MB {
		return fmt.Errorf("total size must be at least 1MB, got %d", c.TotalSize)
	}

	// Check paths
	if err := ValidateMemoryPath(c.PathPrefix); err != nil {
		return fmt.Errorf("invalid path prefix: %w", err)
	}
	if err := ValidateMemoryPath(c.QueuePath); err != nil {
		return fmt.Errorf("invalid queue path: %w", err)
	}

	// Validate buffer sizes
	if len(c.BufferSizes) == 0 {
		return fmt.Errorf("buffer sizes cannot be empty")
	}

	totalPercent := uint32(0)
	for _, pair := range c.BufferSizes {
		if err := pair.Validate(); err != nil {
			return fmt.Errorf("invalid buffer size pair: %w", err)
		}
		if pair.Size > c.TotalSize {
			return fmt.Errorf("buffer size %d exceeds total size %d", pair.Size, c.TotalSize)
		}
		totalPercent += pair.Percent
	}
	if totalPercent != 100 {
		return fmt.Errorf("buffer size percentages must total 100, got %d", totalPercent)
	}

	// Check ARM-specific requirements
	if runtime.GOARCH == "arm64" {
		if c.QueueCap%8 != 0 {
			return fmt.Errorf("queue capacity must be multiple of 8 on ARM, got %d", c.QueueCap)
		}
		for _, pair := range c.BufferSizes {
			if pair.Size%4 != 0 {
				return fmt.Errorf("buffer size must be multiple of 4 on ARM, got %d", pair.Size)
			}
		}
	}

	// Check memory availability
	if c.TotalSize > 0 {
		memInfo, err := mem.VirtualMemory()
		if err == nil && memInfo.Available < uint64(c.TotalSize) {
			return fmt.Errorf("insufficient memory available: need %d, have %d", c.TotalSize, memInfo.Available)
		}
	}

	return nil
}

// PrometheusMonitor implements Monitor using Prometheus metrics
type PrometheusMonitor struct {
	bufferAllocs   prometheus.Counter
	bufferFrees    prometheus.Counter
	memoryUsage    prometheus.Gauge
	memoryPressure prometheus.Gauge
}

// NewPrometheusMonitor creates a new Prometheus-based monitor
func NewPrometheusMonitor(namespace string) *PrometheusMonitor {
	m := &PrometheusMonitor{
		bufferAllocs: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "buffer_allocations_total",
			Help:      "Total number of buffer allocations",
		}),
		bufferFrees: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "buffer_frees_total",
			Help:      "Total number of buffer frees",
		}),
		memoryUsage: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "memory_usage_bytes",
			Help:      "Current memory usage in bytes",
		}),
		memoryPressure: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "memory_pressure_ratio",
			Help:      "Memory pressure ratio (0-1)",
		}),
	}

	prometheus.MustRegister(
		m.bufferAllocs,
		m.bufferFrees,
		m.memoryUsage,
		m.memoryPressure,
	)

	return m
}

func (m *PrometheusMonitor) OnBufferAlloc(size uint32) {
	m.bufferAllocs.Inc()
	m.memoryUsage.Add(float64(size))
}

func (m *PrometheusMonitor) OnBufferFree(size uint32) {
	m.bufferFrees.Inc()
	m.memoryUsage.Sub(float64(size))
}

func (m *PrometheusMonitor) OnMemoryPressure(used, total uint64) {
	if total > 0 {
		m.memoryPressure.Set(float64(used) / float64(total))
	}
}
