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

package shmipc_go

import (
	"io"

	"github.com/srediag/plugin-shm/pkg/memory"
)

// LegacyBufferWriter provides backward compatibility for writing data.
// Deprecated: Use memory.BufferWriter instead.
type LegacyBufferWriter interface {
	// Len returns the current written size of buffer.
	Len() int

	// WriteByte writes a single byte to the buffer.
	io.ByteWriter

	// Reserve allocates size bytes of memory space.
	Reserve(size int) ([]byte, error)

	// WriteBytes copies data to the buffer.
	WriteBytes(data []byte) (n int, err error)

	// WriteString copies a string to the buffer.
	WriteString(string) error
}

// LegacyBufferReader provides backward compatibility for reading data.
// Deprecated: Use memory.BufferReader instead.
type LegacyBufferReader interface {
	// ReadByte reads a single byte from the buffer.
	io.ByteReader

	// Len returns the current unread size of buffer.
	Len() int

	// ReadBytes reads size bytes from the buffer.
	ReadBytes(size int) ([]byte, error)

	// Peek returns size bytes without advancing the read pointer.
	Peek(size int) ([]byte, error)

	// Discard skips size bytes of data.
	Discard(size int) (int, error)

	// ReleasePreviousRead releases memory from previous reads.
	ReleasePreviousRead()

	// ReadString reads size bytes as a string.
	ReadString(size int) (string, error)
}

// LegacyBuffer provides backward compatibility for buffer operations.
// Deprecated: Use memory.ManagedBuffer instead.
type LegacyBuffer interface {
	LegacyBufferReader
	LegacyBufferWriter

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

// legacyBufferWrapper wraps a modern buffer to provide legacy interface
type legacyBufferWrapper struct {
	modern memory.ManagedBuffer
}

// NewLegacyBuffer wraps a modern buffer with legacy interface
func NewLegacyBuffer(buf memory.ManagedBuffer) LegacyBuffer {
	return &legacyBufferWrapper{modern: buf}
}

func (w *legacyBufferWrapper) WriteByte(c byte) error {
	return w.modern.WriteByte(c)
}

func (w *legacyBufferWrapper) WriteBytes(data []byte) (int, error) {
	return w.modern.WriteBytes(data)
}

func (w *legacyBufferWrapper) WriteString(s string) error {
	return w.modern.WriteString(s)
}

func (w *legacyBufferWrapper) ReadByte() (byte, error) {
	return w.modern.ReadByte()
}

func (w *legacyBufferWrapper) ReadBytes(size int) ([]byte, error) {
	return w.modern.ReadBytes(size)
}

func (w *legacyBufferWrapper) ReadString(size int) (string, error) {
	return w.modern.ReadString(size)
}

func (w *legacyBufferWrapper) Peek(size int) ([]byte, error) {
	return w.modern.Peek(size)
}

func (w *legacyBufferWrapper) Discard(size int) (int, error) {
	return w.modern.Discard(size)
}

func (w *legacyBufferWrapper) Len() int {
	return w.modern.Len()
}

func (w *legacyBufferWrapper) Cap() uint32 {
	return w.modern.Cap()
}

func (w *legacyBufferWrapper) Size() uint32 {
	return w.modern.Size()
}

func (w *legacyBufferWrapper) SetSize(size uint32) {
	w.modern.SetSize(size)
}

func (w *legacyBufferWrapper) Reset() {
	w.modern.Reset()
}

func (w *legacyBufferWrapper) Release() {
	w.modern.Release()
}

func (w *legacyBufferWrapper) Reserve(size int) ([]byte, error) {
	return w.modern.Reserve(size)
}

func (w *legacyBufferWrapper) ReleasePreviousRead() {
	w.modern.ReleasePreviousRead()
}
