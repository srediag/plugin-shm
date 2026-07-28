package memory

import (
	"io/ioutil"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/srediag/plugin-shm/pkg/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockLogger struct {
	mock.Mock
}

func (m *mockLogger) Infof(format string, args ...interface{})  { m.Called(format, args) }
func (m *mockLogger) Errorf(format string, args ...interface{}) { m.Called(format, args) }
func (m *mockLogger) Info(arg interface{})                      { m.Called(arg) }
func (m *mockLogger) Error(arg interface{})                     { m.Called(arg) }
func (m *mockLogger) Debug(arg interface{})                     { m.Called(arg) }
func (m *mockLogger) Debugf(format string, args ...interface{}) { m.Called(format, args) }
func (m *mockLogger) Trace(arg interface{})                     { m.Called(arg) }
func (m *mockLogger) Tracef(format string, args ...interface{}) { m.Called(format, args) }
func (m *mockLogger) Warn(arg interface{})                      { m.Called(arg) }
func (m *mockLogger) Warnf(format string, args ...interface{})  { m.Called(format, args) }

func TestNewDebugger(t *testing.T) {
	logger := &mockLogger{}
	bm := &bufferManager{}

	t.Run("Create with valid logger", func(t *testing.T) {
		debugger := NewDebugger(struct{ Logger common.Logger }{Logger: logger}, bm)
		assert.NotNil(t, debugger)
		assert.Equal(t, logger, debugger.logger)
		assert.Equal(t, bm, debugger.bm)
	})

	t.Run("Panic on nil logger", func(t *testing.T) {
		assert.Panics(t, func() {
			NewDebugger(struct{ Logger common.Logger }{Logger: nil}, bm)
		})
	})
}

func TestDebugBufferListDetail(t *testing.T) {
	logger := &mockLogger{}
	bm := &bufferManager{}
	debugger := NewDebugger(struct{ Logger common.Logger }{Logger: logger}, bm)

	t.Run("Handle nonexistent file", func(t *testing.T) {
		logger.On("Errorf", mock.Anything, mock.Anything).Once()
		debugger.DebugBufferListDetail("/nonexistent/path", 100, 20)
		logger.AssertExpectations(t)
	})

	t.Run("Process valid memory file", func(t *testing.T) {
		tmpfile, err := ioutil.TempFile("", "test_memory")
		assert.NoError(t, err)
		defer os.Remove(tmpfile.Name())

		testData := make([]byte, 1024)
		_, err = tmpfile.Write(testData)
		assert.NoError(t, err)
		tmpfile.Close()

		logger.On("Infof", mock.Anything, mock.Anything).Once()
		debugger.DebugBufferListDetail(tmpfile.Name(), 100, 20)
		logger.AssertExpectations(t)
	})
}

func TestComputeFreeSlices(t *testing.T) {
	logger := &mockLogger{}
	debugger := NewDebugger(struct{ Logger common.Logger }{Logger: logger}, nil)

	t.Run("Handle nil buffer manager", func(t *testing.T) {
		result := debugger.ComputeFreeSlices()
		assert.Equal(t, 0, result)
	})

	t.Run("Handle nil buffer list", func(t *testing.T) {
		bm := &bufferManager{}
		debugger.bm = bm
		result := debugger.ComputeFreeSlices()
		assert.Equal(t, 0, result)
	})
}

func TestDebugQueueDetail(t *testing.T) {
	logger := &mockLogger{}
	debugger := NewDebugger(struct{ Logger common.Logger }{Logger: logger}, nil)

	t.Run("Handle invalid file", func(t *testing.T) {
		logger.On("Error", mock.Anything).Once()
		debugger.DebugQueueDetail("/nonexistent/path")
		logger.AssertExpectations(t)
	})

	t.Run("Process queue data", func(t *testing.T) {
		tmpfile, err := ioutil.TempFile("", "test_queue")
		assert.NoError(t, err)
		defer os.Remove(tmpfile.Name())

		testData := make([]byte, 2048) // Enough for both queues
		_, err = tmpfile.Write(testData)
		assert.NoError(t, err)
		tmpfile.Close()

		logger.On("Error", mock.Anything).Times(2)
		debugger.DebugQueueDetail(tmpfile.Name())
		logger.AssertExpectations(t)
	})
}
func TestBufferStats(t *testing.T) {
	t.Run("Buffer stats tracking", func(t *testing.T) {
		key := "test_buffer"
		stat := &bufferStat{
			allocTime:   time.Now(),
			lastAccess:  time.Now(),
			accessCount: 0,
			size:        1024,
		}

		bufferStats.Set(key, stat)
		retrieved, exists := bufferStats.Get(key)
		assert.True(t, exists)
		assert.Equal(t, stat.size, retrieved.size)

		atomic.AddUint64(&retrieved.accessCount, 1)
		assert.Equal(t, uint64(1), retrieved.accessCount)
	})
}
