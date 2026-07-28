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
	"time"
)

// MemMapType defines the type of memory mapping to use
type MemMapType string

const (
	// MemMapTypeDevShmFile uses /dev/shm for shared memory
	MemMapTypeDevShmFile MemMapType = "devshm"
	// MemMapTypeMemFd uses memfd_create for shared memory (Linux 3.17+)
	MemMapTypeMemFd MemMapType = "memfd"
)

// SizePercentPair describes a buffer list's specification
type SizePercentPair struct {
	// Size is the capacity of a single buffer slice
	Size uint32
	// Percent is the percentage of total shared memory to use (1-100)
	Percent uint32
}

// Validate checks if the size-percent pair is valid
func (s SizePercentPair) Validate() error {
	if s.Size == 0 {
		return fmt.Errorf("buffer size cannot be zero")
	}
	if s.Percent == 0 || s.Percent > 100 {
		return fmt.Errorf("percent must be between 1 and 100, got %d", s.Percent)
	}
	return nil
}

// BufferManager manages shared memory buffer allocation and recycling
type BufferManager interface {
	// AllocBuffer allocates a single buffer of the specified size
	AllocBuffer(size uint32) (Buffer, error)

	// AllocBuffers allocates multiple buffers totaling the specified size
	// Returns the allocated buffer list and the total bytes allocated
	AllocBuffers(size uint32) (BufferList, int64)

	// RecycleBuffer returns a buffer to the pool
	RecycleBuffer(buf Buffer)

	// RecycleBuffers returns a chain of buffers to the pool
	RecycleBuffers(bufList BufferList)

	// RemainSize returns the total remaining buffer space in bytes
	RemainSize() uint32

	// Stats returns current buffer manager statistics
	Stats() BufferManagerStats

	// Close releases all resources
	Close() error
}

// Buffer represents a single memory buffer
type Buffer interface {
	// Data returns the buffer's data slice
	Data() []byte

	// Cap returns the buffer's capacity in bytes
	Cap() uint32

	// Size returns the current size of data in the buffer
	Size() uint32

	// SetSize sets the current size of data
	SetSize(size uint32)

	// Reset clears the buffer for reuse
	Reset()

	// Next returns the next buffer in a chain, if any
	Next() Buffer

	// SetNext links this buffer to another
	SetNext(Buffer)

	// Release returns the buffer to its pool
	Release()
}

// BufferList represents a chain of buffers
type BufferList interface {
	// Front returns the first buffer
	Front() Buffer

	// PushBack adds a buffer to the end
	PushBack(Buffer)

	// PopFront removes and returns the first buffer
	PopFront() Buffer

	// IsEmpty checks if the list is empty
	IsEmpty() bool

	// TotalSize returns the sum of all buffer sizes
	TotalSize() uint32
}

// BufferManagerStats provides statistics about buffer usage
type BufferManagerStats struct {
	// TotalBuffers is the total number of buffers managed
	TotalBuffers uint32

	// UsedBuffers is the number of buffers currently in use
	UsedBuffers uint32

	// TotalBytes is the total bytes managed
	TotalBytes uint64

	// UsedBytes is the number of bytes currently in use
	UsedBytes uint64

	// LastAllocation is the time of the last buffer allocation
	LastAllocation time.Time

	// LastRecycle is the time of the last buffer recycle
	LastRecycle time.Time
}

// BufferManagerConfig contains configuration for buffer management
type BufferManagerConfig struct {
	// PathPrefix is the prefix for shared memory paths
	PathPrefix string

	// TotalSize is the total size of shared memory in bytes
	TotalSize uint32

	// BufferSizes specifies the distribution of buffer sizes
	BufferSizes []SizePercentPair

	// MapType specifies the memory mapping type to use
	MapType MemMapType

	// EnableMetrics enables collection of usage metrics
	EnableMetrics bool

	// LockMemory prevents the memory from being swapped
	LockMemory bool
}

// Validate checks if the configuration is valid
func (c *BufferManagerConfig) Validate() error {
	if c.PathPrefix == "" {
		return fmt.Errorf("path prefix cannot be empty")
	}
	if c.TotalSize == 0 {
		return fmt.Errorf("total size cannot be zero")
	}
	if len(c.BufferSizes) == 0 {
		return fmt.Errorf("buffer sizes cannot be empty")
	}

	totalPercent := uint32(0)
	for _, pair := range c.BufferSizes {
		if err := pair.Validate(); err != nil {
			return fmt.Errorf("invalid buffer size pair: %w", err)
		}
		totalPercent += pair.Percent
	}
	if totalPercent != 100 {
		return fmt.Errorf("buffer size percentages must total 100, got %d", totalPercent)
	}

	return nil
}

// NewBufferManager creates a new buffer manager instance
func NewBufferManager(config BufferManagerConfig) (BufferManager, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	// Implementation will be provided by internal package
	return nil, nil
}
