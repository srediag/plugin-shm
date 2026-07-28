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
	"io/ioutil"
	"sync/atomic"
	"time"

	cmap "github.com/orcaman/concurrent-map/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/srediag/plugin-shm/pkg/common"
)

var (
	// Metrics namespace and subsystem
	namespace = "srediag"
	subsystem = "shm"

	// Prometheus metrics
	bufferUsageMetric = prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Subsystem: subsystem,
		Name:      "buffer_usage_bytes",
		Help:      "Current buffer usage in bytes",
	})

	queueSizeMetric = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: namespace,
		Subsystem: subsystem,
		Name:      "queue_size",
		Help:      "Current queue size",
	}, []string{"queue"})

	leakCountMetric = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: namespace,
		Subsystem: subsystem,
		Name:      "memory_leaks_total",
		Help:      "Total number of detected memory leaks",
	})

	// Cache for buffer statistics
	bufferStats = cmap.New[*bufferStat]()
)

func init() {
	// Register metrics with Prometheus
	prometheus.MustRegister(
		bufferUsageMetric,
		queueSizeMetric,
		leakCountMetric,
	)
}

// bufferStat holds statistics for a buffer
type bufferStat struct {
	allocTime   time.Time
	lastAccess  time.Time
	accessCount uint64
	size        uint32
}

// DefaultDebugger implements the common.MemoryDebugger interface
type DefaultDebugger struct {
	logger common.Logger
	bm     *bufferManager
}

// NewDebugger creates a new memory debugger instance
func NewDebugger(cfg struct{ Logger common.Logger }, bm *bufferManager) *DefaultDebugger {
	if cfg.Logger == nil {
		panic("logger is required for memory debugger")
	}
	return &DefaultDebugger{
		logger: cfg.Logger,
		bm:     bm,
	}
}

// DebugBufferListDetail prints detailed information about buffer lists
func (d *DefaultDebugger) DebugBufferListDetail(path string, bufferMgrHeaderSize, bufferHeaderSize int) {
	mem, err := ioutil.ReadFile(path)
	if err != nil {
		d.logger.Errorf("Failed to read memory file: %v", err)
		return
	}

	bm, err := mappingBufferManager(path, mem, 0)
	if err != nil {
		d.logger.Errorf("Failed to map buffer manager: %v", err)
		return
	}

	totalSize := uint64(0)
	expectAllSliceNum := uint32(0)
	for i, list := range bm.lists {
		freeSlices := d.computeFreeSlicesForList(list)
		d.logger.Infof("%d. list capacity:%d size:%d realSize:%d perSliceCap:%d headOffset:%d tailOffset:%d",
			i, *list.cap, *list.size, freeSlices, *list.capPerBuffer, *list.head, *list.tail)
		expectAllSliceNum += *list.cap
		totalSize += uint64(*list.capPerBuffer) * uint64(*list.size)
	}

	bufferUsageMetric.Set(float64(totalSize))

	freeSliceNum := uint32(bm.sliceSize())
	if freeSliceNum != expectAllSliceNum {
		leakCountMetric.Inc()
	}

	d.logger.Infof("summary: memory leak:%t all free slice num:%d expect num:%d total size:%d",
		freeSliceNum != expectAllSliceNum, freeSliceNum, expectAllSliceNum, totalSize)

	if freeSliceNum != expectAllSliceNum {
		d.logger.Info("checking buffer slices in use...")
		d.printLeakInfoForManager(bm, bufferMgrHeaderSize, bufferHeaderSize)
	}
}

// DebugQueueDetail prints detailed information about IO queues
func (d *DefaultDebugger) DebugQueueDetail(path string) {
	mem, err := ioutil.ReadFile(path)
	if err != nil {
		d.logger.Errorf("Failed to read memory file: %v", err)
		return
	}

	sendQueue := mappingQueueFromBytes(mem[len(mem)/2:])
	recvQueue := mappingQueueFromBytes(mem[:len(mem)/2])

	d.printQueueInfo("sendQueue", sendQueue)
	d.printQueueInfo("recvQueue", recvQueue)

	if sendQueue != nil {
		queueSizeMetric.WithLabelValues("send").Set(float64(sendQueue.size()))
	}
	if recvQueue != nil {
		queueSizeMetric.WithLabelValues("recv").Set(float64(recvQueue.size()))
	}
}

// ComputeFreeSlices returns the number of free slices in the current buffer list
func (d *DefaultDebugger) ComputeFreeSlices() int {
	if d.bm == nil {
		return 0
	}
	return d.computeFreeSlicesForList(d.bm.currentList())
}

// PrintLeakInfo prints information about potentially leaked memory
func (d *DefaultDebugger) PrintLeakInfo() {
	if d.bm == nil {
		return
	}
	d.printLeakInfoForManager(d.bm, bufferManagerHeaderSize, bufferHeaderSize)
}

func (d *DefaultDebugger) computeFreeSlicesForList(list *bufferList) int {
	if list == nil {
		return 0
	}

	freeSlices := 0
	offset := atomic.LoadUint32(list.head)
	for {
		freeSlices++
		// Get buffer header
		headerStart := offset * (*list.capPerBuffer + uint32(bufferHeaderSize))
		if headerStart >= uint32(len(list.bufferRegion)) {
			d.logger.Errorf("Buffer list corruption: header offset %d exceeds region length %d",
				headerStart, len(list.bufferRegion))
			break
		}

		bh := bufferHeader(list.bufferRegion[headerStart:])
		hasNext := bh.hasNext()
		if !hasNext && offset != atomic.LoadUint32(list.tail) {
			d.logger.Errorf("Buffer list corruption: expected tail offset %d but got %d, free slices: %d",
				atomic.LoadUint32(list.tail), offset, freeSlices)
		}
		if !hasNext {
			break
		}

		offset = bh.nextBufferOffset()
		if offset >= *list.cap {
			d.logger.Errorf("Buffer list corruption: next offset %d exceeds capacity %d",
				offset, *list.cap)
			break
		}
	}
	return freeSlices
}

func (d *DefaultDebugger) printQueueInfo(name string, q *queue) {
	if q == nil {
		d.logger.Errorf("%s: queue is nil", name)
		return
	}
	d.logger.Infof("%s: cap:%d head:%d tail:%d size:%d flag:%d",
		name, q.cap, *q.head, *q.tail, q.size(), *q.workingFlag)
}

func (d *DefaultDebugger) printLeakInfoForManager(bm *bufferManager, bufferMgrHeaderSize, bufferHeaderSize int) {
	if bm == nil || len(bm.lists) == 0 {
		return
	}

	offsetInShm := bufferMgrHeaderSize
	for i, list := range bm.lists {
		if list == nil || list.bufferRegion == nil {
			continue
		}

		offsetInShm += bufferListHeaderSize
		perBufferSize := *list.capPerBuffer + uint32(bufferHeaderSize)

		for offset := uint32(0); offset < uint32(len(list.bufferRegion)); offset += perBufferSize {
			// Get buffer header
			headerStart := offset
			if headerStart+uint32(bufferHeaderSize) > uint32(len(list.bufferRegion)) {
				break
			}

			bh := bufferHeader(list.bufferRegion[headerStart:])
			if bh.isInUsed() {
				// Update buffer statistics
				bufferKey := string(list.bufferRegion[headerStart : headerStart+uint32(bufferHeaderSize)])
				stat, _ := bufferStats.Get(bufferKey)
				if stat == nil {
					stat = &bufferStat{
						allocTime: time.Now(),
						size:      bh.size(),
					}
					bufferStats.Set(bufferKey, stat)
				}
				stat.lastAccess = time.Now()
				atomic.AddUint64(&stat.accessCount, 1)

				// Get buffer data
				data := bh.data()
				if data != nil {
					d.logger.Infof("List %d, Buffer %d: offset=%d size=%d in_use=true access_count=%d last_access=%v data=%q",
						i, offset/perBufferSize, offsetInShm+int(offset), bh.size(),
						stat.accessCount, stat.lastAccess.Format(time.RFC3339), string(data))
				}
			}
		}
		offsetInShm += len(list.bufferRegion)
	}
}
