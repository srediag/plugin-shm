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
	"sync"
	"sync/atomic"
	"unsafe"

	cmap "github.com/orcaman/concurrent-map/v2"
	"github.com/srediag/plugin-shm/pkg/memory"
	"github.com/valyala/bytebufferpool"
)

// internalBuffer implements memory.ManagedBuffer using shared memory
type internalBuffer struct {
	mu sync.RWMutex

	// Underlying buffer from bytebufferpool
	buf *bytebufferpool.ByteBuffer

	// Memory mapping info
	mappedRegion []byte
	mappedSize   uint32
	offset       uint32

	// Read/Write positions
	readPos  uint32
	writePos uint32

	// Reference counting for cleanup
	refCount int32

	// Pool this buffer belongs to
	pool *internalBufferPool
}

// internalBufferPool implements memory.BufferPool
type internalBufferPool struct {
	// Total capacity of the pool
	capacity uint32

	// Active buffers - key is string representation of offset
	buffers cmap.ConcurrentMap[string, *internalBuffer]

	// Underlying byte buffer pool
	pool bytebufferpool.Pool

	// Memory mapping
	mapping []byte
	offset  uint32
	mu      sync.RWMutex
}

// NewBufferPool creates a new internal buffer pool
func NewBufferPool(capacity uint32) memory.BufferPool {
	return &internalBufferPool{
		capacity: capacity,
		buffers:  cmap.New[*internalBuffer](),
	}
}

func (p *internalBufferPool) Get() memory.ManagedBuffer {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Get buffer from bytebufferpool
	buf := p.pool.Get()

	// Create internal buffer
	b := &internalBuffer{
		buf:        buf,
		pool:       p,
		refCount:   1,
		mappedSize: p.capacity,
	}

	// Map memory region
	if p.mapping != nil {
		b.mappedRegion = p.mapping[p.offset:]
		b.offset = p.offset
		p.offset += p.capacity
	}

	// Track buffer using string key
	key := fmt.Sprintf("%d", b.offset)
	p.buffers.Set(key, b)

	return b
}

func (p *internalBufferPool) Put(buf memory.ManagedBuffer) {
	if b, ok := buf.(*internalBuffer); ok {
		if atomic.AddInt32(&b.refCount, -1) == 0 {
			p.mu.Lock()
			defer p.mu.Unlock()

			// Return to bytebufferpool
			p.pool.Put(b.buf)

			// Remove from tracking using string key
			key := fmt.Sprintf("%d", b.offset)
			p.buffers.Remove(key)

			// Clear mapping
			b.mappedRegion = nil
			b.mappedSize = 0
		}
	}
}

func (p *internalBufferPool) Cap() uint32 {
	return p.capacity
}

func (p *internalBufferPool) Len() int {
	return p.buffers.Count()
}

// Buffer implementation

func (b *internalBuffer) WriteByte(c byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.writePos >= b.mappedSize {
		return io.ErrShortWrite
	}

	if b.mappedRegion != nil {
		b.mappedRegion[b.writePos] = c
	}
	b.writePos++

	return b.buf.WriteByte(c)
}

func (b *internalBuffer) WriteBytes(data []byte) (n int, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(data) == 0 {
		return 0, nil
	}

	if b.writePos+uint32(len(data)) > b.mappedSize {
		return 0, io.ErrShortWrite
	}

	if b.mappedRegion != nil {
		copy(b.mappedRegion[b.writePos:], data)
	}
	b.writePos += uint32(len(data))

	return b.buf.Write(data)
}

func (b *internalBuffer) WriteString(s string) error {
	n, err := b.WriteBytes(*(*[]byte)(unsafe.Pointer(&s)))
	if err != nil {
		return err
	}
	if n < len(s) {
		return io.ErrShortWrite
	}
	return nil
}

func (b *internalBuffer) ReadByte() (byte, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.readPos >= b.writePos {
		return 0, io.EOF
	}

	var c byte
	if b.mappedRegion != nil {
		c = b.mappedRegion[b.readPos]
	} else {
		c = b.buf.B[b.readPos]
	}
	b.readPos++

	return c, nil
}

func (b *internalBuffer) ReadBytes(size int) ([]byte, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if size <= 0 {
		return nil, nil
	}

	if b.readPos+uint32(size) > b.writePos {
		return nil, io.EOF
	}

	var data []byte
	if b.mappedRegion != nil {
		data = make([]byte, size)
		copy(data, b.mappedRegion[b.readPos:b.readPos+uint32(size)])
	} else {
		data = make([]byte, size)
		copy(data, b.buf.B[b.readPos:b.readPos+uint32(size)])
	}
	b.readPos += uint32(size)

	return data, nil
}

func (b *internalBuffer) ReadString(size int) (string, error) {
	data, err := b.ReadBytes(size)
	if err != nil {
		return "", err
	}
	return *(*string)(unsafe.Pointer(&data)), nil
}

func (b *internalBuffer) Peek(size int) ([]byte, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if size <= 0 {
		return nil, nil
	}

	if b.readPos+uint32(size) > b.writePos {
		return nil, io.EOF
	}

	var data []byte
	if b.mappedRegion != nil {
		data = make([]byte, size)
		copy(data, b.mappedRegion[b.readPos:b.readPos+uint32(size)])
	} else {
		data = make([]byte, size)
		copy(data, b.buf.B[b.readPos:b.readPos+uint32(size)])
	}

	return data, nil
}

func (b *internalBuffer) Discard(size int) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if size <= 0 {
		return 0, nil
	}

	if b.readPos+uint32(size) > b.writePos {
		return 0, io.EOF
	}

	b.readPos += uint32(size)
	return size, nil
}

func (b *internalBuffer) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return int(b.writePos - b.readPos)
}

func (b *internalBuffer) Cap() uint32 {
	return b.mappedSize
}

func (b *internalBuffer) Size() uint32 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.writePos
}

func (b *internalBuffer) SetSize(size uint32) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if size <= b.mappedSize {
		b.writePos = size
		if b.readPos > size {
			b.readPos = size
		}
	}
}

func (b *internalBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.readPos = 0
	b.writePos = 0
	b.buf.Reset()
}

func (b *internalBuffer) Release() {
	b.pool.Put(b)
}

func (b *internalBuffer) Reserve(size int) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if size <= 0 {
		return nil, nil
	}

	if b.writePos+uint32(size) > b.mappedSize {
		return nil, io.ErrShortWrite
	}

	var data []byte
	if b.mappedRegion != nil {
		data = b.mappedRegion[b.writePos : b.writePos+uint32(size)]
	} else {
		b.buf.B = append(b.buf.B, make([]byte, size)...)
		data = b.buf.B[b.writePos : b.writePos+uint32(size)]
	}
	b.writePos += uint32(size)

	return data, nil
}

func (b *internalBuffer) ReleasePreviousRead() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.readPos > 0 {
		if b.mappedRegion != nil {
			// Zero out read memory
			for i := uint32(0); i < b.readPos; i++ {
				b.mappedRegion[i] = 0
			}
		}
		// Compact buffer
		copy(b.buf.B, b.buf.B[b.readPos:])
		b.writePos -= b.readPos
		b.readPos = 0
	}
}
