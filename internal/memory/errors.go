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

	"github.com/srediag/plugin-shm/pkg/memory"
)

// Internal errors that map to public errors
var (
	// errNoMoreBuffer indicates that no more buffers are available in the pool
	errNoMoreBuffer = memory.ErrNoMoreBuffer

	// errNoLeftSpace indicates that there is no space left in shared memory
	errNoLeftSpace = memory.ErrShareMemoryNoLeftSpace

	// errFileNameTooLong indicates that the file name exceeds the maximum allowed length
	errFileNameTooLong = memory.ErrFileNameTooLong

	// errOSNotSupported indicates that the current operating system is not supported
	errOSNotSupported = memory.ErrOSNotSupported

	// errArchNotSupported indicates that the current CPU architecture is not supported
	errArchNotSupported = memory.ErrArchNotSupported
)

// Internal error types for memory operations
type memoryError struct {
	op  string // Operation that failed
	err error  // Underlying error
}

func (e *memoryError) Error() string {
	if e.err != nil {
		return fmt.Sprintf("memory operation %q failed: %v", e.op, e.err)
	}
	return fmt.Sprintf("memory operation %q failed", e.op)
}

func (e *memoryError) Unwrap() error {
	return e.err
}

// newMemoryError creates a new memory error
func newMemoryError(op string, err error) error {
	return &memoryError{op: op, err: err}
}

// Error constructors for common operations
func errBufferCorrupted(offset uint32) error {
	return newMemoryError("buffer_access", fmt.Errorf("buffer at offset %d is corrupted", offset))
}

func errInvalidBufferSize(size uint32) error {
	return newMemoryError("buffer_alloc", fmt.Errorf("invalid buffer size: %d", size))
}

func errBufferListFull(listIndex int) error {
	return newMemoryError("buffer_alloc", fmt.Errorf("buffer list %d is full", listIndex))
}

func errInvalidMapping(path string, err error) error {
	return newMemoryError("mapping", fmt.Errorf("failed to map %q: %v", path, err))
}
