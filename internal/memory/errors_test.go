package memory

import (
	"errors"
	"testing"

	"github.com/srediag/plugin-shm/pkg/memory"
	"github.com/stretchr/testify/assert"
)

func TestMemoryError(t *testing.T) {
	t.Run("Error with underlying cause", func(t *testing.T) {
		underlying := errors.New("test error")
		err := newMemoryError("test_op", underlying)
		assert.Contains(t, err.Error(), "test_op")
		assert.Contains(t, err.Error(), underlying.Error())
		assert.Equal(t, underlying, errors.Unwrap(err))
	})

	t.Run("Error without underlying cause", func(t *testing.T) {
		err := newMemoryError("test_op", nil)
		assert.Equal(t, `memory operation "test_op" failed`, err.Error())
		assert.Nil(t, errors.Unwrap(err))
	})
}

func TestErrorConstructors(t *testing.T) {
	t.Run("Buffer Corrupted Error", func(t *testing.T) {
		err := errBufferCorrupted(123)
		assert.Contains(t, err.Error(), "buffer at offset 123 is corrupted")
		assert.Contains(t, err.Error(), "buffer_access")
	})

	t.Run("Invalid Buffer Size Error", func(t *testing.T) {
		err := errInvalidBufferSize(456)
		assert.Contains(t, err.Error(), "invalid buffer size: 456")
		assert.Contains(t, err.Error(), "buffer_alloc")
	})

	t.Run("Buffer List Full Error", func(t *testing.T) {
		err := errBufferListFull(2)
		assert.Contains(t, err.Error(), "buffer list 2 is full")
		assert.Contains(t, err.Error(), "buffer_alloc")
	})

	t.Run("Invalid Mapping Error", func(t *testing.T) {
		underlying := errors.New("permission denied")
		err := errInvalidMapping("/test/path", underlying)
		assert.Contains(t, err.Error(), "failed to map \"/test/path\"")
		assert.Contains(t, err.Error(), underlying.Error())
	})
}

func TestInternalErrorMapping(t *testing.T) {
	t.Run("Error Identity", func(t *testing.T) {
		assert.Equal(t, memory.ErrNoMoreBuffer, errNoMoreBuffer)
		assert.Equal(t, memory.ErrShareMemoryNoLeftSpace, errNoLeftSpace)
		assert.Equal(t, memory.ErrFileNameTooLong, errFileNameTooLong)
		assert.Equal(t, memory.ErrOSNotSupported, errOSNotSupported)
		assert.Equal(t, memory.ErrArchNotSupported, errArchNotSupported)
	})
}
