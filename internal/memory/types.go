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

import "unsafe"

// Buffer header offsets and flags
const (
	bufferSizeOffset = 0  // uint32 - buffer size
	bufferFlagOffset = 4  // uint8 - flags
	bufferNextOffset = 8  // uint32 - next buffer offset
	bufferDataOffset = 20 // start of buffer data

	// Minimum size required for a valid buffer header
	minBufferHeaderSize = bufferDataOffset
)

// Buffer flags
const (
	bufferFlagInUse     = 1 << iota // Buffer is currently in use
	bufferFlagHasNext               // Buffer has a next buffer in chain
	bufferFlagCorrupted             // Buffer data is potentially corrupted
)

// bufferHeader provides operations for reading buffer metadata
type bufferHeader []byte

// validate checks if the buffer header is valid
func (bh bufferHeader) validate() bool {
	return len(bh) >= minBufferHeaderSize
}

// isInUsed returns true if the buffer is currently in use
func (bh bufferHeader) isInUsed() bool {
	if !bh.validate() {
		return false
	}
	return *(*uint8)(unsafe.Pointer(&bh[bufferFlagOffset]))&bufferFlagInUse != 0
}

// hasNext returns true if the buffer has a next buffer in the chain
func (bh bufferHeader) hasNext() bool {
	if !bh.validate() {
		return false
	}
	return *(*uint8)(unsafe.Pointer(&bh[bufferFlagOffset]))&bufferFlagHasNext != 0
}

// nextBufferOffset returns the offset of the next buffer in the chain
func (bh bufferHeader) nextBufferOffset() uint32 {
	if !bh.validate() {
		return 0
	}
	return *(*uint32)(unsafe.Pointer(&bh[bufferNextOffset]))
}

// size returns the size of the buffer data
func (bh bufferHeader) size() uint32 {
	if !bh.validate() {
		return 0
	}
	return *(*uint32)(unsafe.Pointer(&bh[bufferSizeOffset]))
}

// data returns the buffer data as a byte slice
func (bh bufferHeader) data() []byte {
	if !bh.validate() {
		return nil
	}
	size := bh.size()
	if size == 0 {
		return nil
	}
	if len(bh) < int(bufferDataOffset+size) {
		return nil
	}
	return bh[bufferDataOffset : bufferDataOffset+size]
}

// isCorrupted returns true if the buffer data might be corrupted
func (bh bufferHeader) isCorrupted() bool {
	if !bh.validate() {
		return true
	}
	return *(*uint8)(unsafe.Pointer(&bh[bufferFlagOffset]))&bufferFlagCorrupted != 0
}
