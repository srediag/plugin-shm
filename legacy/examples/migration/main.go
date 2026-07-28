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

	legacy "github.com/srediag/plugin-shm/legacy/shmipc-go"
	"github.com/srediag/plugin-shm/pkg/memory"
)

// Legacy code using old interfaces
type LegacyProcessor struct {
	buf legacy.LegacyBuffer
}

func (p *LegacyProcessor) Process(data []byte) ([]byte, error) {
	n, err := p.buf.WriteBytes(data)
	if err != nil {
		return nil, fmt.Errorf("write failed: %w", err)
	}
	if n != len(data) {
		return nil, fmt.Errorf("incomplete write: wrote %d of %d bytes", n, len(data))
	}

	// Process data (uppercase in this example)
	size := p.buf.Size()
	processed, err := p.buf.ReadBytes(int(size))
	if err != nil {
		return nil, fmt.Errorf("read failed: %w", err)
	}

	for i := range processed {
		if processed[i] >= 'a' && processed[i] <= 'z' {
			processed[i] -= 32
		}
	}

	p.buf.Reset()
	return processed, nil
}

// Modern code using new interfaces
type ModernProcessor struct {
	buf memory.ManagedBuffer
}

func (p *ModernProcessor) Process(data []byte) ([]byte, error) {
	if _, err := p.buf.WriteBytes(data); err != nil {
		return nil, fmt.Errorf("write failed: %w", err)
	}

	// Process data (uppercase in this example)
	size := p.buf.Size()
	processed, err := p.buf.ReadBytes(int(size))
	if err != nil {
		return nil, fmt.Errorf("read failed: %w", err)
	}

	for i := range processed {
		if processed[i] >= 'a' && processed[i] <= 'z' {
			processed[i] -= 32
		}
	}

	p.buf.Reset()
	return processed, nil
}

func main() {
	// Create buffer pool
	pool := memory.NewBufferPool(1024)

	// Example data
	data := []byte("Hello, World!")

	// Legacy usage
	fmt.Println("Legacy Processor:")
	legacyBuf := legacy.NewLegacyBuffer(pool.Get())
	legacyProc := &LegacyProcessor{buf: legacyBuf}

	result, err := legacyProc.Process(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Input: %s\nOutput: %s\n", data, result)

	// Modern usage
	fmt.Println("\nModern Processor:")
	modernBuf := pool.Get()
	modernProc := &ModernProcessor{buf: modernBuf}

	result, err = modernProc.Process(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Input: %s\nOutput: %s\n", data, result)

	// Clean up
	legacyBuf.Release()
	modernBuf.Release()
}

/* Example output:
Legacy Processor:
Input: Hello, World!
Output: HELLO, WORLD!

Modern Processor:
Input: Hello, World!
Output: HELLO, WORLD!
*/
