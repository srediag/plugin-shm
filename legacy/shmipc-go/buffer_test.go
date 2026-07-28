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
	"bytes"
	"io"
	"testing"

	"github.com/srediag/plugin-shm/pkg/memory"
)

func TestLegacyBufferWrapper(t *testing.T) {
	pool := memory.NewBufferPool(1024)
	modern := pool.Get()
	legacy := NewLegacyBuffer(modern)
	defer modern.Release()

	t.Run("WriteByte", func(t *testing.T) {
		if err := legacy.WriteByte('a'); err != nil {
			t.Errorf("WriteByte failed: %v", err)
		}
		if legacy.Size() != 1 {
			t.Errorf("Expected size 1, got %d", legacy.Size())
		}
	})

	t.Run("WriteBytes", func(t *testing.T) {
		data := []byte("hello")
		n, err := legacy.WriteBytes(data)
		if err != nil {
			t.Errorf("WriteBytes failed: %v", err)
		}
		if n != len(data) {
			t.Errorf("Expected to write %d bytes, wrote %d", len(data), n)
		}
	})

	t.Run("WriteString", func(t *testing.T) {
		str := "world"
		if err := legacy.WriteString(str); err != nil {
			t.Errorf("WriteString failed: %v", err)
		}
	})

	t.Run("ReadByte", func(t *testing.T) {
		legacy.Reset()
		if err := legacy.WriteByte('x'); err != nil {
			t.Fatal(err)
		}
		b, err := legacy.ReadByte()
		if err != nil {
			t.Errorf("ReadByte failed: %v", err)
		}
		if b != 'x' {
			t.Errorf("Expected 'x', got '%c'", b)
		}
	})

	t.Run("ReadBytes", func(t *testing.T) {
		legacy.Reset()
		data := []byte("test data")
		if _, err := legacy.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		read, err := legacy.ReadBytes(len(data))
		if err != nil {
			t.Errorf("ReadBytes failed: %v", err)
		}
		if !bytes.Equal(read, data) {
			t.Errorf("Expected %q, got %q", data, read)
		}
	})

	t.Run("ReadString", func(t *testing.T) {
		legacy.Reset()
		str := "test string"
		if err := legacy.WriteString(str); err != nil {
			t.Fatal(err)
		}
		read, err := legacy.ReadString(len(str))
		if err != nil {
			t.Errorf("ReadString failed: %v", err)
		}
		if read != str {
			t.Errorf("Expected %q, got %q", str, read)
		}
	})

	t.Run("Peek", func(t *testing.T) {
		legacy.Reset()
		data := []byte("peek test")
		if _, err := legacy.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		peek, err := legacy.Peek(4)
		if err != nil {
			t.Errorf("Peek failed: %v", err)
		}
		if !bytes.Equal(peek, []byte("peek")) {
			t.Errorf("Expected %q, got %q", "peek", peek)
		}
		if legacy.Len() != len(data) {
			t.Errorf("Expected length %d, got %d", len(data), legacy.Len())
		}
	})

	t.Run("Discard", func(t *testing.T) {
		legacy.Reset()
		data := []byte("discard test")
		if _, err := legacy.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		n, err := legacy.Discard(7)
		if err != nil {
			t.Errorf("Discard failed: %v", err)
		}
		if n != 7 {
			t.Errorf("Expected to discard 7 bytes, discarded %d", n)
		}
		if legacy.Len() != len(data)-7 {
			t.Errorf("Expected length %d, got %d", len(data)-7, legacy.Len())
		}
	})

	t.Run("Reserve", func(t *testing.T) {
		legacy.Reset()
		size := 100
		data, err := legacy.Reserve(size)
		if err != nil {
			t.Errorf("Reserve failed: %v", err)
		}
		if len(data) != size {
			t.Errorf("Expected reserved size %d, got %d", size, len(data))
		}
	})

	t.Run("EOF Handling", func(t *testing.T) {
		legacy.Reset()
		_, err := legacy.ReadByte()
		if err != io.EOF {
			t.Errorf("Expected EOF, got %v", err)
		}
		_, err = legacy.ReadBytes(1)
		if err != io.EOF {
			t.Errorf("Expected EOF, got %v", err)
		}
	})

	t.Run("ReleasePreviousRead", func(t *testing.T) {
		legacy.Reset()
		data := []byte("release test")
		if _, err := legacy.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		if _, err := legacy.ReadBytes(7); err != nil {
			t.Fatal(err)
		}
		legacy.ReleasePreviousRead()
		if legacy.Len() != len(data)-7 {
			t.Errorf("Expected length %d, got %d", len(data)-7, legacy.Len())
		}
	})

	t.Run("Interface Compliance", func(t *testing.T) {
		// Verify LegacyBuffer implements all required interfaces
		var _ LegacyBufferReader = legacy
		var _ LegacyBufferWriter = legacy
		var _ LegacyBuffer = legacy
	})
}

func BenchmarkLegacyBuffer(b *testing.B) {
	pool := memory.NewBufferPool(1024)
	modern := pool.Get()
	legacy := NewLegacyBuffer(modern)
	defer modern.Release()

	data := []byte("benchmark test data")

	b.Run("WriteBytes", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			legacy.Reset()
			if _, err := legacy.WriteBytes(data); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ReadBytes", func(b *testing.B) {
		legacy.Reset()
		if _, err := legacy.WriteBytes(data); err != nil {
			b.Fatal(err)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := legacy.ReadBytes(len(data)); err != nil {
				b.Fatal(err)
			}
			legacy.Reset()
			if _, err := legacy.WriteBytes(data); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Reserve", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			legacy.Reset()
			if _, err := legacy.Reserve(len(data)); err != nil {
				b.Fatal(err)
			}
		}
	})
}
