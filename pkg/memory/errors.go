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
	"errors"
	"fmt"
)

// Memory allocation and management errors
var (
	// ErrNoMoreBuffer indicates that there are no more buffers available in the pool
	ErrNoMoreBuffer = errors.New("no more buffer available")

	// ErrShareMemoryNoLeftSpace indicates that there is no more space left in shared memory
	ErrShareMemoryNoLeftSpace = errors.New("no left space in share memory")

	// ErrInvalidBufferSize indicates that the buffer size is invalid
	ErrInvalidBufferSize = errors.New("invalid buffer size")

	// ErrFileNameTooLong indicates that the file name exceeds the maximum allowed length
	ErrFileNameTooLong = errors.New("file name too long")

	// ErrBufferCorrupted indicates that a buffer's metadata is corrupted
	ErrBufferCorrupted = errors.New("buffer metadata corrupted")

	// ErrBufferInUse indicates that a buffer is still in use
	ErrBufferInUse = errors.New("buffer is in use")

	// ErrBufferNotInUse indicates that a buffer is not in use
	ErrBufferNotInUse = errors.New("buffer is not in use")

	// ErrBufferListFull indicates that a buffer list has reached its capacity
	ErrBufferListFull = errors.New("buffer list is full")

	ErrNotEnoughData = errors.New("not enough data")
)

// System compatibility errors
var (
	// ErrOSNotSupported indicates that the current operating system is not supported
	ErrOSNotSupported = errors.New("operating system not supported")

	// ErrArchNotSupported indicates that the current architecture is not supported
	ErrArchNotSupported = errors.New("architecture not supported")

	// ErrPermissionDenied indicates insufficient permissions for an operation
	ErrPermissionDenied = errors.New("permission denied")

	// ErrMemoryLockFailed indicates that memory locking failed
	ErrMemoryLockFailed = errors.New("memory lock failed")

	// ErrMemoryUnlockFailed indicates that memory unlocking failed
	ErrMemoryUnlockFailed = errors.New("memory unlock failed")
)

// Configuration errors
var (
	// ErrInvalidConfig indicates invalid configuration parameters
	ErrInvalidConfig = errors.New("invalid configuration")

	// ErrInvalidPath indicates an invalid file path
	ErrInvalidPath = errors.New("invalid path")

	// ErrInvalidMapType indicates an unsupported memory mapping type
	ErrInvalidMapType = errors.New("invalid memory map type")
)

// MemoryError wraps memory-related errors with additional context
type MemoryError struct {
	Op   string // Operation that failed
	Path string // Related file path, if any
	Err  error  // Underlying error
}

func (e *MemoryError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("memory operation %q on %q failed: %v", e.Op, e.Path, e.Err)
	}
	return fmt.Sprintf("memory operation %q failed: %v", e.Op, e.Err)
}

func (e *MemoryError) Unwrap() error {
	return e.Err
}

// NewMemoryError creates a new memory error
func NewMemoryError(op string, path string, err error) error {
	return &MemoryError{Op: op, Path: path, Err: err}
}

// IsTemporary returns true if the error is likely temporary
func IsTemporary(err error) bool {
	return errors.Is(err, ErrNoMoreBuffer) ||
		errors.Is(err, ErrShareMemoryNoLeftSpace)
}

// IsConfigError returns true if the error is related to configuration
func IsConfigError(err error) bool {
	return errors.Is(err, ErrInvalidConfig) ||
		errors.Is(err, ErrInvalidPath) ||
		errors.Is(err, ErrInvalidMapType)
}

// IsSystemError returns true if the error is related to system compatibility
func IsSystemError(err error) bool {
	return errors.Is(err, ErrOSNotSupported) ||
		errors.Is(err, ErrArchNotSupported) ||
		errors.Is(err, ErrPermissionDenied)
}

// IsBufferError returns true if the error is related to buffer operations
func IsBufferError(err error) bool {
	return errors.Is(err, ErrBufferCorrupted) ||
		errors.Is(err, ErrBufferInUse) ||
		errors.Is(err, ErrBufferNotInUse) ||
		errors.Is(err, ErrBufferListFull)
}
