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
	"sync"
	"unsafe"
)

// BufferHeader represents the metadata for a buffer slice
type BufferHeader interface {
	// NextOffset returns the offset of the next buffer in shared memory
	NextOffset() uint32
	// HasNext returns true if this buffer is linked to another
	HasNext() bool
	// ClearFlags resets all flags to default values
	ClearFlags()
	// SetInUse marks the buffer as currently in use
	SetInUse()
	// IsInUse returns true if the buffer is currently in use
	IsInUse() bool
	// LinkNext links this buffer to another at the given offset
	LinkNext(next uint32)
}

// BufferSlice represents a slice of memory that can be read and written
type BufferSlice interface {
	// Next returns the next buffer slice in the chain
	Next() BufferSlice
	// Reset clears the buffer slice to its initial state
	Reset()
	// Size returns the current size of data in the slice
	Size() int
	// Remain returns the remaining space in the slice
	Remain() int
	// Capacity returns the total capacity of the slice
	Capacity() int
	// Reserve allocates space for writing
	Reserve(size int) ([]byte, error)
	// Prepend adds data to the beginning of the slice
	Prepend(data []byte) error
	// Append adds data to the end of the slice
	Append(data ...byte) int
	// Read reads data from the slice
	Read(size int) ([]byte, error)
	// Peek reads data without advancing the read pointer
	Peek(size int) ([]byte, error)
	// Skip advances the read pointer
	Skip(size int) int
	// Update synchronizes the header with current state
	Update()
}

// SliceList represents a linked list of buffer slices
type SliceList interface {
	// Front returns the first slice in the list
	Front() BufferSlice
	// Back returns the last slice in the list
	Back() BufferSlice
	// Size returns the number of slices in the list
	Size() int
	// PushBack adds a slice to the end of the list
	PushBack(slice BufferSlice)
	// PopFront removes and returns the first slice
	PopFront() BufferSlice
	// SplitFromWrite splits the list at the write position
	SplitFromWrite() BufferSlice
}

// headerImpl implements BufferHeader
type headerImpl struct {
	data []byte
}

func NewBufferHeader(data []byte) BufferHeader {
	return &headerImpl{data: data}
}

func (h *headerImpl) NextOffset() uint32 {
	return *(*uint32)(unsafe.Pointer(&h.data[nextBufferOffset]))
}

func (h *headerImpl) HasNext() bool {
	return (h.data[bufferFlagOffset] & hasNextBufferFlag) > 0
}

func (h *headerImpl) ClearFlags() {
	h.data[bufferFlagOffset] = 0
}

func (h *headerImpl) SetInUse() {
	h.data[bufferFlagOffset] |= sliceInUsedFlag
}

func (h *headerImpl) IsInUse() bool {
	return (h.data[bufferFlagOffset] & sliceInUsedFlag) > 0
}

func (h *headerImpl) LinkNext(next uint32) {
	*(*uint32)(unsafe.Pointer(&h.data[nextBufferOffset])) = next
	h.data[bufferFlagOffset] |= hasNextBufferFlag
}

// sliceImpl implements BufferSlice
type sliceImpl struct {
	header     BufferHeader
	data       []byte
	cap        uint32
	start      uint32
	offset     uint32
	readIndex  int
	writeIndex int
	isFromShm  bool
	next       BufferSlice
	pool       *sync.Pool
}

// NewBufferSlice creates a new buffer slice
func NewBufferSlice(header []byte, data []byte, offset uint32, isFromShm bool) BufferSlice {
	s := &sliceImpl{
		data:      data,
		offset:    offset,
		isFromShm: isFromShm,
		pool: &sync.Pool{
			New: func() interface{} {
				return &sliceImpl{}
			},
		},
	}
	if isFromShm && header != nil {
		s.header = NewBufferHeader(header)
		s.cap = *(*uint32)(unsafe.Pointer(&header[bufferCapOffset]))
		s.start = *(*uint32)(unsafe.Pointer(&header[bufferDataStartOffset]))
		s.readIndex = int(s.start)
		s.writeIndex = int(s.start + *(*uint32)(unsafe.Pointer(&header[bufferSizeOffset])))
	} else {
		s.cap = uint32(cap(data))
	}
	return s
}

func (s *sliceImpl) Next() BufferSlice {
	return s.next
}

func (s *sliceImpl) Reset() {
	if s.header != nil {
		*(*uint32)(unsafe.Pointer(&s.data[bufferSizeOffset])) = 0
		*(*uint32)(unsafe.Pointer(&s.data[bufferDataStartOffset])) = 0
		s.header.ClearFlags()
	}
	s.writeIndex = 0
	s.readIndex = 0
	s.next = nil
}

func (s *sliceImpl) Size() int {
	return s.writeIndex - s.readIndex
}

func (s *sliceImpl) Remain() int {
	return int(s.cap) - s.writeIndex
}

func (s *sliceImpl) Capacity() int {
	return int(s.cap)
}

func (s *sliceImpl) Reserve(size int) ([]byte, error) {
	start := s.writeIndex
	remain := s.Remain()
	if remain >= size {
		s.writeIndex += size
		return s.data[start:s.writeIndex], nil
	}
	return nil, ErrNoMoreBuffer
}

func (s *sliceImpl) Prepend(data []byte) error {
	// TODO: Implement prepend functionality
	return nil
}

func (s *sliceImpl) Append(data ...byte) int {
	if len(data) == 0 {
		return 0
	}
	copySize := copy(s.data[s.writeIndex:], data)
	s.writeIndex += copySize
	return copySize
}

func (s *sliceImpl) Read(size int) ([]byte, error) {
	unRead := s.Size()
	if unRead < size {
		size = unRead
		return s.data[s.readIndex : s.readIndex+size], ErrNotEnoughData
	}
	data := s.data[s.readIndex : s.readIndex+size]
	s.readIndex += size
	return data, nil
}

func (s *sliceImpl) Peek(size int) ([]byte, error) {
	origin := s.readIndex
	data, err := s.Read(size)
	s.readIndex = origin
	return data, err
}

func (s *sliceImpl) Skip(size int) int {
	unRead := s.Size()
	if unRead > size {
		s.readIndex += size
		return size
	}
	s.readIndex += unRead
	return unRead
}

func (s *sliceImpl) Update() {
	if s.header != nil {
		*(*uint32)(unsafe.Pointer(&s.data[bufferSizeOffset])) = uint32(s.Size())
		*(*uint32)(unsafe.Pointer(&s.data[bufferDataStartOffset])) = s.start
		if s.next != nil {
			s.header.LinkNext(s.next.(*sliceImpl).offset)
		}
	}
}

// sliceListImpl implements SliceList
type sliceListImpl struct {
	front      BufferSlice
	write      BufferSlice
	back       BufferSlice
	size       int
	writeIndex int
}

// NewSliceList creates a new slice list
func NewSliceList() SliceList {
	return &sliceListImpl{}
}

func (l *sliceListImpl) Front() BufferSlice {
	return l.front
}

func (l *sliceListImpl) Back() BufferSlice {
	return l.back
}

func (l *sliceListImpl) Size() int {
	return l.size
}

func (l *sliceListImpl) PushBack(slice BufferSlice) {
	if slice == nil {
		return
	}

	if l.size > 0 {
		if back, ok := l.back.(*sliceImpl); ok {
			back.next = slice
		}
	} else {
		l.front = slice
	}

	l.back = slice
	l.size++
}

func (l *sliceListImpl) PopFront() BufferSlice {
	if l.size == 0 {
		return nil
	}

	front := l.front
	l.size--
	l.front = front.Next()

	if l.size == 0 {
		l.front = nil
		l.back = nil
	}

	return front
}

func (l *sliceListImpl) SplitFromWrite() BufferSlice {
	if write, ok := l.write.(*sliceImpl); ok {
		nextHead := write.next
		l.back = l.write
		write.next = nil
		nextSize := 0
		for s := nextHead; s != nil; s = s.Next() {
			nextSize++
		}
		l.size -= nextSize
		return nextHead
	}
	return nil
}
