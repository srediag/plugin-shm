/*
 * Copyright 2023 CloudWeGo Authors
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

package common

import (
	"os"
	"runtime"
	"sync"
	"time"
	"unsafe"
)

// TimerPool provides a pool of reusable timers to reduce GC pressure
var TimerPool = &sync.Pool{
	New: func() interface{} {
		timer := time.NewTimer(time.Hour * 1e6)
		timer.Stop()
		return timer
	},
}

// AsyncSendError attempts to send an error on a channel without blocking
func AsyncSendError(ch chan error, err error) {
	if ch == nil {
		return
	}
	select {
	case ch <- err:
	default:
	}
}

// AsyncNotify signals a waiting goroutine without blocking
func AsyncNotify(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// MinUint32 returns the minimum of two uint32 values
func MinUint32(a, b uint32) uint32 {
	if a < b {
		return a
	}
	return b
}

// MinInt returns the minimum of two int values
func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// MaxInt returns the maximum of two int values
func MaxInt(a, b int) int {
	if a < b {
		return b
	}
	return a
}

// StringToBytes converts a string to a byte slice without copying.
// Note: The returned byte slice must not be modified as it shares memory with the original string.
// This is a zero-allocation conversion but requires careful handling.
func StringToBytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// BytesToString converts a byte slice to a string without copying.
// Note: The input byte slice must not be modified after this conversion.
func BytesToString(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// PathExists checks if a file or directory exists
func PathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil || os.IsExist(err)
}

// IsArmArchitecture checks if the current architecture is ARM-based
func IsArmArchitecture() bool {
	return runtime.GOARCH == "arm" || runtime.GOARCH == "arm64"
}

// SafeRemoveFile safely removes a file if it exists and is not a directory.
// Returns true if the file was successfully removed or false if:
// - The file doesn't exist
// - The path is a directory
// - There was an error removing the file
func SafeRemoveFile(filename string) bool {
	fileInfo, err := os.Stat(filename)
	if err != nil {
		return false
	}

	if fileInfo.IsDir() {
		return false
	}

	return os.Remove(filename) == nil
}

// GetGoroutineID returns the ID of the current goroutine.
// This is useful for debugging and logging purposes.
func GetGoroutineID() int64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	// Parse the goroutine ID from the first line of the stack trace
	// Format: "goroutine 1234 [running]"
	for i := 10; i < n; i++ {
		if buf[i] == ' ' {
			id := int64(0)
			for j := 10; j < i; j++ {
				id = id*10 + int64(buf[j]-'0')
			}
			return id
		}
	}
	return -1
}
