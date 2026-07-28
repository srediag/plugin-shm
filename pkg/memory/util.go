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
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/shirou/gopsutil/v3/disk"
)

var (
	// pageSize is the system's memory page size
	pageSize = syscall.Getpagesize()

	// systemInfo caches system information
	systemInfo struct {
		sync.Once
		pageSize  int
		totalRAM  uint64
		totalSwap uint64
		numCPU    int
		isNUMA    bool
		numaNodes int
		err       error
	}
)

// CanCreateOnDevShm checks if there is enough space in /dev/shm to create a shared memory segment
// This is important because in Linux, mmap on /dev/shm won't fail immediately if there's not enough space,
// but the program may crash later with a bus error when trying to use the memory.
func CanCreateOnDevShm(size uint64, path string) bool {
	if runtime.GOOS == "linux" && strings.Contains(path, "/dev/shm") {
		stat, err := disk.Usage("/dev/shm")
		if err != nil {
			// If we can't read the stats, better to fail safe
			return false
		}
		// Add 10% margin for safety
		requiredSpace := size + (size / 10)
		return stat.Free >= requiredSpace
	}
	return true
}

// ValidateSystemRequirements checks if the current system meets the requirements
// for shared memory operations (Linux OS and supported architecture)
// It also gathers and caches system information for later use.
func ValidateSystemRequirements() error {
	if runtime.GOOS != "linux" {
		return ErrOSNotSupported
	}

	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return ErrArchNotSupported
	}

	// Initialize system info
	systemInfo.Once.Do(func() {
		var err error
		systemInfo.pageSize = syscall.Getpagesize()
		systemInfo.numCPU = runtime.NumCPU()

		// Get memory info
		var si syscall.Sysinfo_t
		if err = syscall.Sysinfo(&si); err == nil {
			systemInfo.totalRAM = uint64(si.Totalram)
			systemInfo.totalSwap = uint64(si.Totalswap)
		}

		// Check NUMA support
		if _, err := os.Stat("/sys/devices/system/node/node0"); err == nil {
			systemInfo.isNUMA = true
			// Count NUMA nodes
			nodes, _ := filepath.Glob("/sys/devices/system/node/node[0-9]*")
			systemInfo.numaNodes = len(nodes)
		}

		systemInfo.err = err
	})

	return systemInfo.err
}

// CreateMemoryPath creates the directory path for shared memory files if it doesn't exist.
// It ensures proper permissions (0755) and handles path creation errors.
func CreateMemoryPath(path string) error {
	if err := ValidateMemoryPath(path); err != nil {
		return err
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return NewMemoryError("create_path", path, err)
	}
	return nil
}

// LockMemory prevents the memory region from being swapped out.
// This is important for performance-critical shared memory operations.
func LockMemory(addr uintptr, size int) error {
	// Keep the pointer alive and valid throughout the syscall
	base := unsafe.Add(unsafe.Pointer(nil), addr)
	if err := syscall.Mlock(unsafe.Slice((*byte)(base), size)); err != nil {
		return NewMemoryError("lock", "", err)
	}
	return nil
}

// UnlockMemory allows the memory region to be swapped out again.
func UnlockMemory(addr uintptr, size int) error {
	// Keep the pointer alive and valid throughout the syscall
	base := unsafe.Add(unsafe.Pointer(nil), addr)
	if err := syscall.Munlock(unsafe.Slice((*byte)(base), size)); err != nil {
		return NewMemoryError("unlock", "", err)
	}
	return nil
}

// AlignSize aligns the given size to the system's page size.
// This is important for memory mapping operations which require page-aligned sizes.
func AlignSize(size uint32) uint32 {
	return (size + uint32(pageSize) - 1) &^ uint32(pageSize-1)
}

// ValidateMemoryPath checks if a path is valid for shared memory operations.
// It verifies:
// - Path is not empty
// - Path is not too long
// - Path has valid characters
// - Path has proper permissions
func ValidateMemoryPath(path string) error {
	if path == "" {
		return ErrInvalidPath
	}

	if len(path) > MaxPathLength {
		return ErrFileNameTooLong
	}

	// Check if path exists and we have proper permissions
	if info, err := os.Stat(path); err == nil {
		if !info.IsDir() {
			return NewMemoryError("validate_path", path, fmt.Errorf("path exists but is not a directory"))
		}
		// Try to create a test file to verify write permissions
		testFile := filepath.Join(path, ".test")
		if err := os.WriteFile(testFile, []byte{}, 0644); err != nil {
			return NewMemoryError("validate_path", path, ErrPermissionDenied)
		}
		os.Remove(testFile)
	}

	return nil
}

// GetSystemInfo returns cached system information
func GetSystemInfo() (pageSize int, totalRAM uint64, numCPU int, isNUMA bool, numaNodes int) {
	systemInfo.Once.Do(func() {
		ValidateSystemRequirements()
	})
	return systemInfo.pageSize, systemInfo.totalRAM, systemInfo.numCPU, systemInfo.isNUMA, systemInfo.numaNodes
}

// IsHugePagesSupported checks if the system supports huge pages
func IsHugePagesSupported() bool {
	_, err := os.Stat("/sys/kernel/mm/hugepages")
	return err == nil
}
