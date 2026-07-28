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

import "time"

// BlockIO defines the interface for blocking I/O operations
type BlockIO interface {
	// ReadFull reads exactly len(data) bytes into data
	ReadFull(data []byte) error

	// WriteFull writes all data bytes
	WriteFull(data []byte) error

	// SendFileDescriptor sends a file descriptor over the connection
	SendFileDescriptor(fd int) error

	// ReadFileDescriptor reads a file descriptor from the connection
	ReadFileDescriptor() (fd int, err error)
}

// BlockIOConfig contains configuration for blocking I/O operations
type BlockIOConfig struct {
	// ReadTimeout specifies the timeout for read operations
	ReadTimeout time.Duration

	// WriteTimeout specifies the timeout for write operations
	WriteTimeout time.Duration

	// BufferSize specifies the size of internal buffers
	BufferSize int
}

// NewBlockIO creates a new BlockIO instance with the given file descriptor
func NewBlockIO(fd int, config BlockIOConfig) BlockIO {
	// Implementation will be provided by internal package
	return nil
}
