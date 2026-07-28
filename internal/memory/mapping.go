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
	"sync/atomic"
	"unsafe"

	"github.com/valyala/bytebufferpool"
)

const (
	// Header sizes
	bufferHeaderSize = 20 // size(4) + flags(4) + next(4) + reserved(8)
)

var (
	// Pool for temporary buffers
	bufferPool bytebufferpool.Pool
)

// queue represents a shared memory queue
type queue struct {
	cap         uint32
	head        *uint32
	tail        *uint32
	workingFlag *uint32
}

// size returns the current number of items in the queue
func (q *queue) size() uint32 {
	if q == nil {
		return 0
	}
	head := atomic.LoadUint32(q.head)
	tail := atomic.LoadUint32(q.tail)
	if tail >= head {
		return tail - head
	}
	return q.cap - head + tail
}

// mappingBufferManager creates a buffer manager from shared memory
func mappingBufferManager(path string, mem []byte, offset uint32) (*bufferManager, error) {
	if len(mem) < int(offset)+bufferManagerHeaderSize {
		return nil, errNoLeftSpace
	}

	bm := &bufferManager{
		mem:  mem,
		path: path,
	}

	// Map the lists
	listOffset := offset + bufferManagerHeaderSize
	for listOffset+bufferListHeaderSize <= uint32(len(mem)) {
		list := &bufferList{
			size:         (*int32)(unsafe.Pointer(&mem[listOffset])),
			cap:          (*uint32)(unsafe.Pointer(&mem[listOffset+4])),
			head:         (*uint32)(unsafe.Pointer(&mem[listOffset+8])),
			tail:         (*uint32)(unsafe.Pointer(&mem[listOffset+12])),
			capPerBuffer: (*uint32)(unsafe.Pointer(&mem[listOffset+16])),
			counter:      (*int32)(unsafe.Pointer(&mem[listOffset+20])),
			bufferRegion: mem[listOffset+bufferListHeaderSize:],
		}
		bm.lists = append(bm.lists, list)

		// Move to next list
		listSize := uint32(len(list.bufferRegion))
		if listSize == 0 {
			break
		}
		listOffset += bufferListHeaderSize + listSize
	}

	return bm, nil
}

// mappingQueueFromBytes creates a queue from shared memory
func mappingQueueFromBytes(mem []byte) *queue {
	if len(mem) < 16 { // Minimum size for queue header
		return nil
	}

	return &queue{
		cap:         *(*uint32)(unsafe.Pointer(&mem[0])),
		head:        (*uint32)(unsafe.Pointer(&mem[4])),
		tail:        (*uint32)(unsafe.Pointer(&mem[8])),
		workingFlag: (*uint32)(unsafe.Pointer(&mem[12])),
	}
}

// currentList returns the first buffer list in the manager
func (bm *bufferManager) currentList() *bufferList {
	if bm == nil || len(bm.lists) == 0 {
		return nil
	}
	return bm.lists[0]
}

// sliceSize returns the total number of slices across all lists
func (bm *bufferManager) sliceSize() int {
	if bm == nil {
		return 0
	}
	size := 0
	for _, list := range bm.lists {
		if list != nil && list.size != nil {
			size += int(*list.size)
		}
	}
	return size
}
