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
	"io"

	"github.com/valyala/bytebufferpool"
)

// BufferWriter defines methods for writing data to a memory buffer.
type BufferWriter interface {
	// Len returns the current written size of buffer.
	// It traverses all underlying slices to compute the size.
	Len() int

	// WriteByte writes a single byte to the buffer.
	io.ByteWriter

	// Reserve allocates size bytes of memory space.
	// Returns the reserved slice and any error.
	// The returned slice can be used for zero-copy writes.
	Reserve(size int) ([]byte, error)

	// WriteBytes copies data to the buffer.
	// Returns number of bytes written and any error.
	WriteBytes(data []byte) (n int, err error)

	// WriteString copies a string to the buffer.
	WriteString(s string) error
}

// BufferReader defines methods for reading data from a memory buffer.
type BufferReader interface {
	// ReadByte reads a single byte from the buffer.
	io.ByteReader

	// Len returns the current unread size of buffer.
	// It traverses all underlying slices to compute the size.
	Len() int

	// ReadBytes reads size bytes from the buffer.
	// May block if size is greater than Len().
	// The returned slice becomes invalid after ReleasePreviousRead().
	ReadBytes(size int) ([]byte, error)

	// Peek returns size bytes from the buffer without advancing the read pointer.
	// Unlike ReadBytes, Peek does not affect Len().
	// The returned slice becomes invalid after ReleasePreviousRead().
	Peek(size int) ([]byte, error)

	// Discard skips size bytes of data.
	// Blocks until enough data is available.
	Discard(size int) (int, error)

	// ReleasePreviousRead releases memory from previous ReadBytes/Peek calls.
	// Must be called when those slices are no longer needed.
	ReleasePreviousRead()

	// ReadString reads size bytes and returns them as a string.
	// More efficient than converting ReadBytes result.
	ReadString(size int) (string, error)
}

// ManagedBuffer represents a memory buffer that can be read and written.
type ManagedBuffer interface {
	BufferReader
	BufferWriter

	// Reset clears the buffer contents
	Reset()

	// Release returns the buffer to its pool
	Release()

	// Cap returns the buffer capacity
	Cap() uint32

	// Size returns current data size
	Size() uint32

	// SetSize sets current data size
	SetSize(size uint32)
}

// BufferPool manages a pool of ManagedBuffer objects
type BufferPool interface {
	// Get returns a ManagedBuffer from the pool
	Get() ManagedBuffer

	// Put returns a ManagedBuffer to the pool
	Put(buf ManagedBuffer)

	// Cap returns total capacity of the pool
	Cap() uint32

	// Len returns number of buffers in the pool
	Len() int
}

// NewBufferPool creates a new buffer pool with the given capacity
func NewBufferPool(capacity uint32) BufferPool {
	return &bufferPool{
		pool: bytebufferpool.Pool{},
		cap:  capacity,
	}
}

type bufferPool struct {
	pool bytebufferpool.Pool
	cap  uint32
}

func (p *bufferPool) Get() ManagedBuffer {
	buf := p.pool.Get()
	return &managedBuffer{buf: buf}
}

func (p *bufferPool) Put(buf ManagedBuffer) {
	if b, ok := buf.(*managedBuffer); ok {
		p.pool.Put(b.buf)
	}
}

func (p *bufferPool) Cap() uint32 {
	return p.cap
}

func (p *bufferPool) Len() int {
	// bytebufferpool doesn't expose pool size
	return 0
}

type managedBuffer struct {
	buf *bytebufferpool.ByteBuffer
}

func (b *managedBuffer) WriteByte(c byte) error {
	return b.buf.WriteByte(c)
}

func (b *managedBuffer) WriteBytes(data []byte) (int, error) {
	return b.buf.Write(data)
}

func (b *managedBuffer) WriteString(s string) error {
	_, err := b.buf.WriteString(s)
	return err
}

func (b *managedBuffer) ReadByte() (byte, error) {
	if b.buf.Len() == 0 {
		return 0, io.EOF
	}
	c := b.buf.B[0]
	b.buf.B = b.buf.B[1:]
	return c, nil
}

func (b *managedBuffer) ReadBytes(size int) ([]byte, error) {
	if size > b.buf.Len() {
		return nil, io.EOF
	}
	data := b.buf.B[:size]
	b.buf.B = b.buf.B[size:]
	return data, nil
}

func (b *managedBuffer) ReadString(size int) (string, error) {
	data, err := b.ReadBytes(size)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (b *managedBuffer) Peek(size int) ([]byte, error) {
	if size > b.buf.Len() {
		return nil, io.EOF
	}
	return b.buf.B[:size], nil
}

func (b *managedBuffer) Discard(size int) (int, error) {
	if size > b.buf.Len() {
		return 0, io.EOF
	}
	b.buf.B = b.buf.B[size:]
	return size, nil
}

func (b *managedBuffer) Len() int {
	return b.buf.Len()
}

func (b *managedBuffer) Cap() uint32 {
	return uint32(len(b.buf.B))
}

func (b *managedBuffer) Size() uint32 {
	return uint32(b.buf.Len())
}

func (b *managedBuffer) SetSize(size uint32) {
	if int(size) <= len(b.buf.B) {
		b.buf.B = b.buf.B[:size]
	}
}

func (b *managedBuffer) Reset() {
	b.buf.Reset()
}

func (b *managedBuffer) Release() {
	b.buf.Reset()
}

func (b *managedBuffer) Reserve(size int) ([]byte, error) {
	if size <= 0 {
		return nil, nil
	}
	start := b.buf.Len()
	b.buf.B = append(b.buf.B, make([]byte, size)...)
	return b.buf.B[start : start+size], nil
}

func (b *managedBuffer) ReleasePreviousRead() {
	// Not needed for this implementation since we copy data
}
