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
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/srediag/plugin-shm/pkg/memory"
)

var (
	bufferOps = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "buffer_operations_total",
		Help: "Total number of buffer operations",
	}, []string{"operation"})

	bufferBytes = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "buffer_bytes",
		Help: "Current buffer sizes in bytes",
	}, []string{"type"})
)

func main() {
	// Create a buffer pool
	pool := memory.NewBufferPool(64 * memory.MB)

	// Create worker pool
	workers := 4
	jobs := make(chan []byte, 100)
	results := make(chan []byte, 100)
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			processData(id, pool, jobs, results)
		}(i)
	}

	// Producer
	go func() {
		for i := 0; i < 20; i++ {
			data := []byte(fmt.Sprintf("test data %d", i))
			jobs <- data
			bufferOps.WithLabelValues("enqueue").Inc()
			time.Sleep(100 * time.Millisecond)
		}
		close(jobs)
	}()

	// Consumer
	go func() {
		for result := range results {
			fmt.Printf("Processed: %s\n", string(result))
			bufferOps.WithLabelValues("dequeue").Inc()
		}
	}()

	// Wait for workers
	wg.Wait()
	close(results)

	// Print metrics
	fmt.Println("\nMetrics:")
	metrics, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		log.Fatal(err)
	}
	for _, mf := range metrics {
		if mf.GetName() == "buffer_operations_total" {
			for _, m := range mf.GetMetric() {
				fmt.Printf("Operation %s: %v\n",
					m.GetLabel()[0].GetValue(),
					m.GetCounter().GetValue())
			}
		}
	}
}

func processData(id int, pool memory.BufferPool, jobs <-chan []byte, results chan<- []byte) {
	for data := range jobs {
		// Get buffer from pool
		buf := pool.Get()
		bufferOps.WithLabelValues("alloc").Inc()

		// Write data
		if _, err := buf.WriteBytes(data); err != nil {
			log.Printf("Worker %d write error: %v", id, err)
			pool.Put(buf)
			continue
		}
		bufferBytes.WithLabelValues("written").Set(float64(buf.Size()))

		// Process data (uppercase in this example)
		processed := make([]byte, buf.Size())
		read, err := buf.ReadBytes(int(buf.Size()))
		if err != nil {
			log.Printf("Worker %d read error: %v", id, err)
			pool.Put(buf)
			continue
		}
		for i, b := range read {
			if b >= 'a' && b <= 'z' {
				processed[i] = b - 32
			} else {
				processed[i] = b
			}
		}
		bufferOps.WithLabelValues("process").Inc()

		// Write back processed data
		buf.Reset()
		if _, err := buf.WriteBytes(processed); err != nil {
			log.Printf("Worker %d write back error: %v", id, err)
			pool.Put(buf)
			continue
		}

		// Read final result
		result, err := buf.ReadBytes(int(buf.Size()))
		if err != nil {
			log.Printf("Worker %d final read error: %v", id, err)
			pool.Put(buf)
			continue
		}

		// Return buffer to pool
		pool.Put(buf)
		bufferOps.WithLabelValues("free").Inc()

		// Send result
		results <- result
	}
}
