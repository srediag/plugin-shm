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
	"testing"
)

func TestBufferHeader(t *testing.T) {
	data := make([]byte, bufferHeaderSize)
	header := NewBufferHeader(data)

	t.Run("NextOffset", func(t *testing.T) {
		header.LinkNext(123)
		if header.NextOffset() != 123 {
			t.Errorf("Expected next offset 123, got %d", header.NextOffset())
		}
	})

	t.Run("HasNext", func(t *testing.T) {
		if header.HasNext() != true {
			t.Error("Expected HasNext to be true after LinkNext")
		}
		header.ClearFlags()
		if header.HasNext() != false {
			t.Error("Expected HasNext to be false after ClearFlags")
		}
	})

	t.Run("InUse", func(t *testing.T) {
		if header.IsInUse() != false {
			t.Error("Expected IsInUse to be false initially")
		}
		header.SetInUse()
		if header.IsInUse() != true {
			t.Error("Expected IsInUse to be true after SetInUse")
		}
	})
}

func TestBufferSlice(t *testing.T) {
	header := make([]byte, bufferHeaderSize)
	data := make([]byte, DefaultBufferSize)
	slice := NewBufferSlice(header, data, 0, true)

	t.Run("Size", func(t *testing.T) {
		if slice.Size() != 0 {
			t.Errorf("Expected initial size 0, got %d", slice.Size())
		}
		slice.Append([]byte("test")...)
		if slice.Size() != 4 {
			t.Errorf("Expected size 4 after append, got %d", slice.Size())
		}
	})

	t.Run("Remain", func(t *testing.T) {
		slice.Reset()
		if slice.Remain() != DefaultBufferSize {
			t.Errorf("Expected remain %d, got %d", DefaultBufferSize, slice.Remain())
		}
		slice.Append([]byte("test")...)
		if slice.Remain() != DefaultBufferSize-4 {
			t.Errorf("Expected remain %d, got %d", DefaultBufferSize-4, slice.Remain())
		}
	})

	t.Run("Reserve", func(t *testing.T) {
		slice.Reset()
		data, err := slice.Reserve(100)
		if err != nil {
			t.Errorf("Reserve failed: %v", err)
		}
		if len(data) != 100 {
			t.Errorf("Expected reserved size 100, got %d", len(data))
		}
		if slice.Size() != 100 {
			t.Errorf("Expected size 100 after reserve, got %d", slice.Size())
		}
	})

	t.Run("Append", func(t *testing.T) {
		slice.Reset()
		n := slice.Append([]byte("hello")...)
		if n != 5 {
			t.Errorf("Expected to append 5 bytes, got %d", n)
		}
		if slice.Size() != 5 {
			t.Errorf("Expected size 5 after append, got %d", slice.Size())
		}
	})

	t.Run("Read", func(t *testing.T) {
		slice.Reset()
		slice.Append([]byte("test data")...)
		data, err := slice.Read(4)
		if err != nil {
			t.Errorf("Read failed: %v", err)
		}
		if !bytes.Equal(data, []byte("test")) {
			t.Errorf("Expected to read 'test', got '%s'", data)
		}
		if slice.Size() != 5 {
			t.Errorf("Expected size 5 after read, got %d", slice.Size())
		}
	})

	t.Run("Peek", func(t *testing.T) {
		slice.Reset()
		slice.Append([]byte("test data")...)
		data, err := slice.Peek(4)
		if err != nil {
			t.Errorf("Peek failed: %v", err)
		}
		if !bytes.Equal(data, []byte("test")) {
			t.Errorf("Expected to peek 'test', got '%s'", data)
		}
		if slice.Size() != 9 {
			t.Errorf("Expected size 9 after peek, got %d", slice.Size())
		}
	})

	t.Run("Skip", func(t *testing.T) {
		slice.Reset()
		slice.Append([]byte("test data")...)
		n := slice.Skip(4)
		if n != 4 {
			t.Errorf("Expected to skip 4 bytes, got %d", n)
		}
		if slice.Size() != 5 {
			t.Errorf("Expected size 5 after skip, got %d", slice.Size())
		}
	})
}

func TestSliceList(t *testing.T) {
	list := NewSliceList()

	t.Run("Empty", func(t *testing.T) {
		if list.Size() != 0 {
			t.Errorf("Expected empty list size 0, got %d", list.Size())
		}
		if list.Front() != nil {
			t.Error("Expected nil front in empty list")
		}
		if list.Back() != nil {
			t.Error("Expected nil back in empty list")
		}
	})

	t.Run("PushBack", func(t *testing.T) {
		slice := NewBufferSlice(nil, make([]byte, 100), 0, false)
		list.PushBack(slice)
		if list.Size() != 1 {
			t.Errorf("Expected size 1 after push, got %d", list.Size())
		}
		if list.Front() != slice {
			t.Error("Expected front to be pushed slice")
		}
		if list.Back() != slice {
			t.Error("Expected back to be pushed slice")
		}
	})

	t.Run("PopFront", func(t *testing.T) {
		slice := list.PopFront()
		if slice == nil {
			t.Error("Expected non-nil slice from pop")
		}
		if list.Size() != 0 {
			t.Errorf("Expected size 0 after pop, got %d", list.Size())
		}
		if list.Front() != nil {
			t.Error("Expected nil front after pop")
		}
		if list.Back() != nil {
			t.Error("Expected nil back after pop")
		}
	})

	t.Run("Multiple", func(t *testing.T) {
		slice1 := NewBufferSlice(nil, make([]byte, 100), 0, false)
		slice2 := NewBufferSlice(nil, make([]byte, 100), 0, false)
		list.PushBack(slice1)
		list.PushBack(slice2)
		if list.Size() != 2 {
			t.Errorf("Expected size 2, got %d", list.Size())
		}
		if list.Front() != slice1 {
			t.Error("Expected front to be first slice")
		}
		if list.Back() != slice2 {
			t.Error("Expected back to be second slice")
		}
	})
}

func BenchmarkBufferSlice(b *testing.B) {
	header := make([]byte, bufferHeaderSize)
	data := make([]byte, DefaultBufferSize)
	slice := NewBufferSlice(header, data, 0, true)
	testData := []byte("benchmark test data")

	b.Run("Append", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			slice.Reset()
			slice.Append(testData...)
		}
	})

	b.Run("Read", func(b *testing.B) {
		slice.Reset()
		slice.Append(testData...)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			slice.Reset()
			slice.Append(testData...)
			_, _ = slice.Read(len(testData))
		}
	})

	b.Run("Reserve", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			slice.Reset()
			_, _ = slice.Reserve(len(testData))
		}
	})
}
