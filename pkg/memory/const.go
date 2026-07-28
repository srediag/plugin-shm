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

// Memory size constants
const (
	// KB represents one kilobyte
	KB = 1024
	// MB represents one megabyte
	MB = 1024 * KB
	// GB represents one gigabyte
	GB = 1024 * MB
)

// Memory management constants
const (
	// DefaultSharedMemoryCapacity is the default size of shared memory segments (32MB)
	DefaultSharedMemoryCapacity = 32 * MB

	// DefaultSingleBufferSize is the default size for individual buffers (4KB)
	DefaultSingleBufferSize = 4 * KB

	// MinBufferSize is the minimum allowed buffer size (1KB)
	MinBufferSize = KB

	// MaxBufferSize is the maximum allowed buffer size (16MB)
	MaxBufferSize = 16 * MB

	// BufferPathSuffix is appended to shared memory paths for buffer segments
	BufferPathSuffix = "_buffer"

	// MemfdCreateName is the name used when creating memfd segments
	MemfdCreateName = "shmipc"
)

// Queue-related constants
const (
	// DefaultQueueCapacity is the default capacity of queues
	DefaultQueueCapacity = 8192

	// MinQueueCapacity is the minimum allowed queue capacity
	MinQueueCapacity = 64

	// MaxQueueCapacity is the maximum allowed queue capacity
	MaxQueueCapacity = 65536

	// QueueElementLength is the size of each queue element in bytes
	QueueElementLength = 12

	// QueueCount is the number of queues per session
	QueueCount = 2
)

// Memory descriptor constants
const (
	// MemfdDataLength is the length of memfd data in bytes
	MemfdDataLength = 4

	// MemfdCount is the number of memfd descriptors
	MemfdCount = 2

	// MaxMemfdNameLength is the maximum length of a memfd name
	MaxMemfdNameLength = 249 // From Linux kernel limits
)

// System limits
const (
	// MaxPathLength is the maximum length of a file path
	MaxPathLength = 4096 // PATH_MAX on Linux

	// MaxFileNameLength is the maximum length of a file name
	MaxFileNameLength = 255 // NAME_MAX on Linux

	// MaxOpenFiles is the recommended maximum number of open files
	MaxOpenFiles = 1024
)

// Memory protection flags
const (
	// ProtNone means no access
	ProtNone = 0x0
	// ProtRead means read-only access
	ProtRead = 0x1
	// ProtWrite means write-only access
	ProtWrite = 0x2
	// ProtExec means execution access
	ProtExec = 0x4
	// ProtReadWrite means read-write access
	ProtReadWrite = ProtRead | ProtWrite
)
