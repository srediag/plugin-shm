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

// Buffer header layout offsets
const (
	// Buffer header offsets
	bufferCapOffset       = 0  // 4 bytes: capacity
	bufferSizeOffset      = 4  // 4 bytes: current size
	bufferDataStartOffset = 8  // 4 bytes: data start position
	nextBufferOffset      = 12 // 4 bytes: next buffer offset
	bufferFlagOffset      = 16 // 1 byte: flags
	bufferHeaderSize      = 20 // Total header size

	// Buffer flags
	sliceInUsedFlag    = 1 << 0 // Buffer is in use
	hasNextBufferFlag  = 1 << 1 // Buffer has next in chain
	sliceCorruptedFlag = 1 << 2 // Buffer is corrupted
)

// Default buffer sizes
const (
	DefaultBufferSize     = 4 * KB
	DefaultLargeBuffer    = 32 * KB
	DefaultMaxBufferSize  = 128 * KB
	DefaultMinBufferSize  = 1 * KB
	DefaultBufferPoolSize = 64 * MB
)
