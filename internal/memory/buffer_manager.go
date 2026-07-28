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
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/srediag/plugin-shm/pkg/memory"
)

const (
	bufferListHeaderSize    = 36 // size(4) + cap(4) + head(4) + tail(4) + capPerBuffer(4) + push(8) + pop(8)
	bufferManagerHeaderSize = 8  // listSize(4) + cap(4)
)

// bufferManager implements memory.BufferManager
type bufferManager struct {
	lists        []*bufferList
	mem          []byte
	minSliceSize uint32
	maxSliceSize uint32
	path         string
	refCount     int32
	mmapType     memory.MemMapType
	memFd        int
	mu           sync.RWMutex
}

// bufferList manages a list of same-sized buffers
type bufferList struct {
	size         *int32
	cap          *uint32
	head         *uint32
	tail         *uint32
	capPerBuffer *uint32
	counter      *int32
	bufferRegion []byte
	offsetInShm  uint32
}

// buffer implements memory.Buffer
type buffer struct {
	data        []byte
	header      []byte
	offsetInShm uint32
	isFromShm   bool
	next        *buffer
	currentSize uint32
}

// linkedBufferList implements memory.BufferList
type linkedBufferList struct {
	front *buffer
	back  *buffer
}

// NewBufferManager creates a new buffer manager
func NewBufferManager(config memory.BufferManagerConfig) (memory.BufferManager, error) {
	if config.TotalSize == 0 {
		return nil, memory.ErrInvalidBufferSize
	}

	// Sort buffer sizes for efficient allocation
	sort.Slice(config.BufferSizes, func(i, j int) bool {
		return config.BufferSizes[i].Size < config.BufferSizes[j].Size
	})

	// Validate size percentages
	var totalPercent uint32
	for _, pair := range config.BufferSizes {
		totalPercent += pair.Percent
	}
	if totalPercent != 100 {
		return nil, fmt.Errorf("buffer size percentages must total 100, got %d", totalPercent)
	}

	var (
		mem []byte
		fd  int
		err error
	)

	switch config.MapType {
	case memory.MemMapTypeMemFd:
		fd, mem, err = createMemFdMapping(config.PathPrefix, config.TotalSize)
	case memory.MemMapTypeDevShmFile:
		fd, mem, err = createDevShmMapping(config.PathPrefix, config.TotalSize)
	default:
		return nil, fmt.Errorf("unsupported memory map type: %s", config.MapType)
	}

	if err != nil {
		return nil, err
	}

	bm := &bufferManager{
		mem:      mem,
		path:     config.PathPrefix,
		mmapType: config.MapType,
		memFd:    fd,
	}

	// Initialize buffer lists
	if err := bm.initBufferLists(config.BufferSizes, config.TotalSize); err != nil {
		bm.Close()
		return nil, err
	}

	return bm, nil
}

func createMemFdMapping(prefix string, size uint32) (int, []byte, error) {
	// Fallback to anonymous mapping if memfd is not available
	mem, err := syscall.Mmap(-1, 0, int(size),
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_ANONYMOUS|syscall.MAP_SHARED)
	if err != nil {
		return -1, nil, err
	}
	return -1, mem, nil
}

func createDevShmMapping(prefix string, size uint32) (int, []byte, error) {
	path := filepath.Join("/dev/shm", prefix)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return -1, nil, err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_EXCL, 0644)
	if err != nil {
		return -1, nil, err
	}
	defer file.Close()

	if err := file.Truncate(int64(size)); err != nil {
		os.Remove(path)
		return -1, nil, err
	}

	mem, err := syscall.Mmap(int(file.Fd()), 0, int(size), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		os.Remove(path)
		return -1, nil, err
	}

	return int(file.Fd()), mem, nil
}

// initBufferLists initializes buffer lists based on size specifications
func (bm *bufferManager) initBufferLists(sizes []memory.SizePercentPair, totalSize uint32) error {
	offset := uint32(bufferManagerHeaderSize)
	bm.lists = make([]*bufferList, len(sizes))

	for i, pair := range sizes {
		size := pair.Size
		percent := pair.Percent
		listSize := (totalSize - offset) * percent / 100

		if listSize < size+bufferListHeaderSize {
			return memory.ErrInvalidBufferSize
		}

		list := &bufferList{
			offsetInShm:  offset,
			bufferRegion: bm.mem[offset : offset+listSize],
		}

		// Initialize list header pointers
		list.size = (*int32)(unsafe.Pointer(&bm.mem[offset]))
		list.cap = (*uint32)(unsafe.Pointer(&bm.mem[offset+4]))
		list.head = (*uint32)(unsafe.Pointer(&bm.mem[offset+8]))
		list.tail = (*uint32)(unsafe.Pointer(&bm.mem[offset+12]))
		list.capPerBuffer = (*uint32)(unsafe.Pointer(&bm.mem[offset+16]))
		list.counter = (*int32)(unsafe.Pointer(&bm.mem[offset+20]))

		// Set initial values
		*list.size = 0
		*list.cap = (listSize - bufferListHeaderSize) / (size + bufferHeaderSize)
		*list.head = 0
		*list.tail = 0
		*list.capPerBuffer = size

		bm.lists[i] = list
		offset += listSize
	}

	return nil
}

// Buffer implementation methods
func (b *buffer) Data() []byte {
	return b.data
}

func (b *buffer) Size() uint32 {
	return b.currentSize
}

func (b *buffer) Cap() uint32 {
	return uint32(cap(b.data))
}

func (b *buffer) SetSize(size uint32) {
	b.currentSize = size
}

func (b *buffer) Reset() {
	b.currentSize = 0
	for i := range b.data {
		b.data[i] = 0
	}
}

func (b *buffer) Next() memory.Buffer {
	if b.next == nil {
		return nil
	}
	return b.next
}

func (b *buffer) SetNext(next memory.Buffer) {
	if next == nil {
		b.next = nil
		return
	}
	if nextBuf, ok := next.(*buffer); ok {
		b.next = nextBuf
	}
}

// BufferManager implementation methods
func (bm *bufferManager) AllocBuffer(size uint32) (memory.Buffer, error) {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	// Find appropriate buffer list
	var targetList *bufferList
	for _, list := range bm.lists {
		if *list.capPerBuffer >= size {
			targetList = list
			break
		}
	}

	if targetList == nil {
		return nil, memory.ErrNoMoreBuffer
	}

	// Check if list has available buffers
	if atomic.LoadInt32(targetList.size) >= int32(*targetList.cap) {
		return nil, memory.ErrNoMoreBuffer
	}

	// Allocate new buffer
	bufOffset := targetList.offsetInShm + bufferListHeaderSize +
		(*targetList.tail)*(*targetList.capPerBuffer+uint32(bufferHeaderSize))

	buf := &buffer{
		header:      bm.mem[bufOffset : bufOffset+uint32(bufferHeaderSize)],
		data:        bm.mem[bufOffset+uint32(bufferHeaderSize) : bufOffset+uint32(bufferHeaderSize)+size],
		offsetInShm: bufOffset,
		isFromShm:   true,
		currentSize: size,
	}

	// Update list metadata
	atomic.AddInt32(targetList.size, 1)
	atomic.AddUint32(targetList.tail, 1)
	if *targetList.tail >= *targetList.cap {
		*targetList.tail = 0
	}

	return buf, nil
}

func (bm *bufferManager) AllocBuffers(size uint32) (memory.BufferList, int64) {
	list := &linkedBufferList{}
	allocated := int64(0)
	remaining := size

	for remaining > 0 {
		buf, err := bm.AllocBuffer(remaining)
		if err != nil {
			break
		}
		list.PushBack(buf)
		allocated += int64(buf.Cap())
		remaining -= buf.Cap()
	}

	return list, allocated
}

func (bm *bufferManager) RecycleBuffer(buf memory.Buffer) {
	if b, ok := buf.(*buffer); ok && b.isFromShm {
		b.Reset()
	}
}

func (bm *bufferManager) RecycleBuffers(bufList memory.BufferList) {
	for buf := bufList.Front(); buf != nil; buf = buf.Next() {
		bm.RecycleBuffer(buf)
	}
}

func (bm *bufferManager) RemainSize() uint32 {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	var remainSize uint32
	for _, list := range bm.lists {
		if list == nil {
			continue
		}
		// Calculate remaining space in this list
		usedBuffers := uint32(*list.size)
		totalBuffers := *list.cap
		if usedBuffers < totalBuffers {
			remainSize += (totalBuffers - usedBuffers) * *list.capPerBuffer
		}
	}
	return remainSize
}

// LinkedBufferList implementation
func (l *linkedBufferList) Front() memory.Buffer {
	return l.front
}

func (l *linkedBufferList) PushBack(buf memory.Buffer) {
	if b, ok := buf.(*buffer); ok {
		if l.back == nil {
			l.front = b
			l.back = b
		} else {
			l.back.SetNext(b)
			l.back = b
		}
	}
}

func (l *linkedBufferList) PopFront() memory.Buffer {
	if l.front == nil {
		return nil
	}
	b := l.front
	l.front = b.next
	if l.front == nil {
		l.back = nil
	}
	b.next = nil
	return b
}

func (l *linkedBufferList) IsEmpty() bool {
	return l.front == nil
}

// Close implements memory.BufferManager
func (bm *bufferManager) Close() error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	if bm.mem != nil {
		if err := syscall.Munmap(bm.mem); err != nil {
			return err
		}
		bm.mem = nil
	}

	if bm.memFd != 0 {
		if err := syscall.Close(bm.memFd); err != nil {
			return err
		}
		bm.memFd = 0
	}

	if bm.mmapType == memory.MemMapTypeDevShmFile && bm.path != "" {
		if err := os.Remove(bm.path); err != nil {
			return err
		}
	}

	return nil
}

func (b *buffer) Release() {
	// Implementation depends on the buffer pool management strategy
	// For now, we'll just clear the data
	if b.isFromShm {
		for i := range b.data {
			b.data[i] = 0
		}
	}
}

// Stats returns current buffer manager statistics
func (bm *bufferManager) Stats() memory.BufferManagerStats {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	stats := memory.BufferManagerStats{
		TotalBytes: uint64(len(bm.mem)),
	}

	for _, list := range bm.lists {
		if list == nil {
			continue
		}
		stats.TotalBuffers += *list.cap
		stats.UsedBuffers += uint32(*list.size)
		stats.UsedBytes += uint64(*list.size) * uint64(*list.capPerBuffer)
	}

	return stats
}

// TotalSize returns the sum of all buffer sizes in the list
func (l *linkedBufferList) TotalSize() uint32 {
	var total uint32
	for b := l.front; b != nil; b = b.next {
		total += b.Size()
	}
	return total
}
