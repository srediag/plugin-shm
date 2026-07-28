package memory

import (
	"sync"
	"testing"

	"github.com/srediag/plugin-shm/pkg/memory"
	"github.com/stretchr/testify/assert"
)

func TestNewBufferManager(t *testing.T) {
	t.Run("Invalid Total Size", func(t *testing.T) {
		config := memory.BufferManagerConfig{
			TotalSize: 0,
		}
		bm, err := NewBufferManager(config)
		assert.Error(t, err)
		assert.Nil(t, bm)
	})

	t.Run("Invalid Percentage Total", func(t *testing.T) {
		config := memory.BufferManagerConfig{
			TotalSize: 1024,
			BufferSizes: []memory.SizePercentPair{
				{Size: 128, Percent: 40},
				{Size: 256, Percent: 40},
			},
		}
		bm, err := NewBufferManager(config)
		assert.Error(t, err)
		assert.Nil(t, bm)
	})

	t.Run("Valid Configuration", func(t *testing.T) {
		config := memory.BufferManagerConfig{
			TotalSize: 1024 * 1024,
			BufferSizes: []memory.SizePercentPair{
				{Size: 128, Percent: 30},
				{Size: 256, Percent: 30},
				{Size: 512, Percent: 40},
			},
			MapType: memory.MemMapTypeMemFd,
		}
		bm, err := NewBufferManager(config)
		assert.NoError(t, err)
		assert.NotNil(t, bm)
		defer bm.Close()
	})
}

func TestBufferManagerConcurrency(t *testing.T) {
	config := memory.BufferManagerConfig{
		TotalSize: 1024 * 1024,
		BufferSizes: []memory.SizePercentPair{
			{Size: 128, Percent: 100},
		},
		MapType: memory.MemMapTypeMemFd,
	}

	bm, err := NewBufferManager(config)
	assert.NoError(t, err)
	defer bm.Close()

	var wg sync.WaitGroup
	workers := 10
	iterations := 100

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				buf, err := bm.AllocBuffer(128)
				if err == nil {
					assert.NotNil(t, buf)
					assert.Equal(t, uint32(128), buf.Cap())
					bm.RecycleBuffer(buf)
				}
			}
		}()
	}
	wg.Wait()
}

func TestLinkedBufferListOperations(t *testing.T) {
	list := &linkedBufferList{}

	t.Run("Empty List", func(t *testing.T) {
		assert.True(t, list.IsEmpty())
		assert.Nil(t, list.Front())
		assert.Nil(t, list.PopFront())
	})

	t.Run("Push and Pop Operations", func(t *testing.T) {
		buf1 := &buffer{currentSize: 128}
		buf2 := &buffer{currentSize: 256}

		list.PushBack(buf1)
		assert.False(t, list.IsEmpty())
		assert.Equal(t, buf1, list.Front())

		list.PushBack(buf2)
		assert.Equal(t, uint32(384), list.TotalSize())

		popped := list.PopFront()
		assert.Equal(t, buf1, popped)
		assert.Equal(t, buf2, list.Front())

		popped = list.PopFront()
		assert.Equal(t, buf2, popped)
		assert.True(t, list.IsEmpty())
	})
}

func TestBufferManagerStats(t *testing.T) {
	config := memory.BufferManagerConfig{
		TotalSize: 1024 * 1024,
		BufferSizes: []memory.SizePercentPair{
			{Size: 256, Percent: 50},
			{Size: 512, Percent: 50},
		},
		MapType: memory.MemMapTypeMemFd,
	}

	bm, err := NewBufferManager(config)
	assert.NoError(t, err)
	defer bm.Close()

	stats := bm.Stats()
	assert.Equal(t, uint64(1024*1024), stats.TotalBytes)
	assert.Equal(t, uint64(0), stats.UsedBytes)

	buf, err := bm.AllocBuffer(256)
	assert.NoError(t, err)

	statsAfterAlloc := bm.Stats()
	assert.Greater(t, statsAfterAlloc.UsedBuffers, uint32(0))
	assert.Greater(t, statsAfterAlloc.UsedBytes, uint64(0))

	bm.RecycleBuffer(buf)
}
