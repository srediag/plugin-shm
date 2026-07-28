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
	"bytes"
	"io"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBufferPool(t *testing.T) {
	pool := NewBufferPool(1024)

	t.Run("Get and Put", func(t *testing.T) {
		buf := pool.Get()
		if buf == nil {
			t.Fatal("Expected non-nil buffer")
		}
		if buf.Cap() != 1024 {
			t.Errorf("Expected capacity 1024, got %d", buf.Cap())
		}
		pool.Put(buf)
	})

	t.Run("Concurrent Access", func(t *testing.T) {
		var wg sync.WaitGroup
		errCount := atomic.Int32{}

		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				buf := pool.Get()
				if buf == nil {
					errCount.Add(1)
					return
				}
				pool.Put(buf)
			}()
		}
		wg.Wait()

		if errCount.Load() > 0 {
			t.Errorf("Got %d nil buffers during concurrent access", errCount.Load())
		}
	})
}

func TestBuffer(t *testing.T) {
	pool := NewBufferPool(1024)
	buf := pool.Get()
	defer pool.Put(buf)

	t.Run("WriteByte", func(t *testing.T) {
		buf.Reset()
		if err := buf.WriteByte('a'); err != nil {
			t.Errorf("WriteByte failed: %v", err)
		}
		if buf.Size() != 1 {
			t.Errorf("Expected size 1, got %d", buf.Size())
		}
	})

	t.Run("WriteBytes", func(t *testing.T) {
		buf.Reset()
		data := []byte("hello")
		n, err := buf.WriteBytes(data)
		if err != nil {
			t.Errorf("WriteBytes failed: %v", err)
		}
		if n != len(data) {
			t.Errorf("Expected to write %d bytes, wrote %d", len(data), n)
		}
	})

	t.Run("WriteString", func(t *testing.T) {
		buf.Reset()
		str := "world"
		if err := buf.WriteString(str); err != nil {
			t.Errorf("WriteString failed: %v", err)
		}
	})

	t.Run("ReadByte", func(t *testing.T) {
		buf.Reset()
		if err := buf.WriteByte('x'); err != nil {
			t.Fatal(err)
		}
		b, err := buf.ReadByte()
		if err != nil {
			t.Errorf("ReadByte failed: %v", err)
		}
		if b != 'x' {
			t.Errorf("Expected 'x', got '%c'", b)
		}
	})

	t.Run("ReadBytes", func(t *testing.T) {
		buf.Reset()
		data := []byte("test data")
		if _, err := buf.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		read, err := buf.ReadBytes(len(data))
		if err != nil {
			t.Errorf("ReadBytes failed: %v", err)
		}
		if !bytes.Equal(read, data) {
			t.Errorf("Expected %q, got %q", data, read)
		}
	})

	t.Run("ReadString", func(t *testing.T) {
		buf.Reset()
		str := "test string"
		if err := buf.WriteString(str); err != nil {
			t.Fatal(err)
		}
		read, err := buf.ReadString(len(str))
		if err != nil {
			t.Errorf("ReadString failed: %v", err)
		}
		if read != str {
			t.Errorf("Expected %q, got %q", str, read)
		}
	})

	t.Run("Peek", func(t *testing.T) {
		buf.Reset()
		data := []byte("peek test")
		if _, err := buf.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		peek, err := buf.Peek(4)
		if err != nil {
			t.Errorf("Peek failed: %v", err)
		}
		if !bytes.Equal(peek, []byte("peek")) {
			t.Errorf("Expected %q, got %q", "peek", string(peek))
		}
		if buf.Len() != len(data) {
			t.Errorf("Expected length %d, got %d", len(data), buf.Len())
		}
	})

	t.Run("Discard", func(t *testing.T) {
		buf.Reset()
		data := []byte("discard test")
		if _, err := buf.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		n, err := buf.Discard(7)
		if err != nil {
			t.Errorf("Discard failed: %v", err)
		}
		if n != 7 {
			t.Errorf("Expected to discard 7 bytes, discarded %d", n)
		}
		if buf.Len() != len(data)-7 {
			t.Errorf("Expected length %d, got %d", len(data)-7, buf.Len())
		}
	})

	t.Run("Reserve", func(t *testing.T) {
		buf.Reset()
		size := 100
		data, err := buf.Reserve(size)
		if err != nil {
			t.Errorf("Reserve failed: %v", err)
		}
		if len(data) != size {
			t.Errorf("Expected reserved size %d, got %d", size, len(data))
		}
	})

	t.Run("EOF Handling", func(t *testing.T) {
		buf.Reset()
		_, err := buf.ReadByte()
		if err != io.EOF {
			t.Errorf("Expected EOF, got %v", err)
		}
		_, err = buf.ReadBytes(1)
		if err != io.EOF {
			t.Errorf("Expected EOF, got %v", err)
		}
	})

	t.Run("ReleasePreviousRead", func(t *testing.T) {
		buf.Reset()
		data := []byte("release test")
		if _, err := buf.WriteBytes(data); err != nil {
			t.Fatal(err)
		}
		if _, err := buf.ReadBytes(7); err != nil {
			t.Fatal(err)
		}
		buf.ReleasePreviousRead()
		if buf.Len() != len(data)-7 {
			t.Errorf("Expected length %d, got %d", len(data)-7, buf.Len())
		}
	})
}

func TestBufferConcurrency(t *testing.T) {
	pool := NewBufferPool(1024)
	buf := pool.Get()
	defer pool.Put(buf)

	t.Run("Concurrent Read/Write", func(t *testing.T) {
		var wg sync.WaitGroup
		errChan := make(chan error, 10)

		// Writers
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func(n int) {
				defer wg.Done()
				data := []byte("test")
				if _, err := buf.WriteBytes(data); err != nil {
					errChan <- err
				}
			}(i)
		}

		// Readers
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func(n int) {
				defer wg.Done()
				if _, err := buf.Peek(2); err != nil && err != io.EOF {
					errChan <- err
				}
			}(i)
		}

		wg.Wait()
		close(errChan)

		for err := range errChan {
			t.Errorf("Concurrent operation failed: %v", err)
		}
	})
}

func BenchmarkBuffer(b *testing.B) {
	pool := NewBufferPool(1024)
	buf := pool.Get()
	defer pool.Put(buf)
	data := []byte("benchmark test data")

	b.Run("WriteBytes", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			if _, err := buf.WriteBytes(data); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ReadBytes", func(b *testing.B) {
		buf.Reset()
		if _, err := buf.WriteBytes(data); err != nil {
			b.Fatal(err)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := buf.ReadBytes(len(data)); err != nil {
				b.Fatal(err)
			}
			buf.Reset()
			if _, err := buf.WriteBytes(data); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Reserve", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			buf.Reset()
			if _, err := buf.Reserve(len(data)); err != nil {
				b.Fatal(err)
			}
		}
	})
}
