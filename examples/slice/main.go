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

package main

import (
	"fmt"
	"log"
	"sync"

	"github.com/srediag/plugin-shm/pkg/memory"
)

// SliceProcessor demonstrates buffer slice processing
type SliceProcessor struct {
	list memory.SliceList
}

// NewSliceProcessor creates a new processor
func NewSliceProcessor() *SliceProcessor {
	return &SliceProcessor{
		list: memory.NewSliceList(),
	}
}

// Process handles data in slices
func (p *SliceProcessor) Process(data [][]byte) error {
	// Create slices for each data chunk
	for _, chunk := range data {
		slice := memory.NewBufferSlice(nil, make([]byte, len(chunk)*2), 0, false)
		if n := slice.Append(chunk...); n != len(chunk) {
			return fmt.Errorf("failed to write chunk: wrote %d of %d bytes", n, len(chunk))
		}
		p.list.PushBack(slice)
	}

	// Process each slice
	for p.list.Size() > 0 {
		slice := p.list.PopFront()
		if slice == nil {
			break
		}

		// Read data
		data, err := slice.Read(slice.Size())
		if err != nil {
			return fmt.Errorf("failed to read slice: %w", err)
		}

		// Process data (uppercase in this example)
		for i := range data {
			if data[i] >= 'a' && data[i] <= 'z' {
				data[i] -= 32
			}
		}

		// Write back
		slice.Reset()
		if n := slice.Append(data...); n != len(data) {
			return fmt.Errorf("failed to write back: wrote %d of %d bytes", n, len(data))
		}

		fmt.Printf("Processed: %s\n", data)
	}

	return nil
}

func main() {
	// Create test data
	data := [][]byte{
		[]byte("hello"),
		[]byte("world"),
		[]byte("example"),
	}

	// Single processor example
	fmt.Println("Single Processor:")
	proc := NewSliceProcessor()
	if err := proc.Process(data); err != nil {
		log.Fatal(err)
	}

	// Concurrent processing example
	fmt.Println("\nConcurrent Processing:")
	var wg sync.WaitGroup
	processors := 3
	chunks := len(data)
	results := make(chan []byte, chunks)

	// Start processors
	for i := 0; i < processors; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			proc := NewSliceProcessor()

			// Process subset of data
			start := (id * chunks) / processors
			end := ((id + 1) * chunks) / processors
			if end > chunks {
				end = chunks
			}

			if err := proc.Process(data[start:end]); err != nil {
				log.Printf("Processor %d failed: %v", id, err)
				return
			}
		}(i)
	}

	// Wait for processors
	wg.Wait()
	close(results)

	// Print results
	for result := range results {
		fmt.Printf("Result: %s\n", result)
	}
}

/* Example output:
Single Processor:
Processed: HELLO
Processed: WORLD
Processed: EXAMPLE

Concurrent Processing:
Processed: HELLO
Processed: WORLD
Processed: EXAMPLE
*/
