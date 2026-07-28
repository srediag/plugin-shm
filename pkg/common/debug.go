/*
 * Copyright 2024 CloudWeGo Authors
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

// MemoryDebugger provides an interface for debugging shared memory operations
type MemoryDebugger interface {
	// DebugBufferListDetail prints detailed information about buffer lists in shared memory
	// path: path to the shared memory file or device
	// bufferMgrHeaderSize: size of the buffer manager header in bytes
	// bufferHeaderSize: size of individual buffer headers in bytes
	DebugBufferListDetail(path string, bufferMgrHeaderSize, bufferHeaderSize int)

	// DebugQueueDetail prints detailed information about IO queues in shared memory
	// path: path to the shared memory file or device
	DebugQueueDetail(path string)

	// ComputeFreeSlices returns the number of free slices in a buffer list
	ComputeFreeSlices() int

	// PrintLeakInfo prints information about potentially leaked memory
	// including buffer metadata and payload content
	PrintLeakInfo()
}

// DebugConfig holds configuration for memory debugging
type DebugConfig struct {
	// Enabled indicates whether debugging is enabled
	Enabled bool

	// LogLevel sets the verbosity of debug output
	LogLevel LogLevel

	// Logger is used for debug output
	Logger Logger
}
