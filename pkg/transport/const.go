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

package transport

import "time"

// Protocol version constants
const (
	// CurrentProtocolVersion is the current version supported
	CurrentProtocolVersion uint8 = 2
	// MaxSupportedProtocolVersion is the maximum version that can be handled
	MaxSupportedProtocolVersion uint8 = 3
	// ProtocolMagicNumber is used to identify valid protocol messages
	ProtocolMagicNumber uint16 = 0x7758
)

// Protocol message header sizes
const (
	// SizeOfLength is the size of the length field in bytes
	SizeOfLength = 4
	// SizeOfMagic is the size of the magic number field in bytes
	SizeOfMagic = 2
	// SizeOfVersion is the size of the version field in bytes
	SizeOfVersion = 1
	// SizeOfType is the size of the message type field in bytes
	SizeOfType = 1
	// HeaderSize is the total size of the message header
	HeaderSize = SizeOfLength + SizeOfMagic + SizeOfVersion + SizeOfType
)

// Session state types
type SessionState uint32

const (
	// StateDefault is the normal operating state
	StateDefault SessionState = iota
	// StateHotRestart indicates hot restart in progress
	StateHotRestart
	// StateHotRestartDone indicates hot restart completed
	StateHotRestartDone
)

// Session configuration constants
const (
	// DefaultQueueCapacity is the default capacity for session queues
	DefaultQueueCapacity = 8192

	// HotRestartCheckTimeout is the timeout for hot restart checks
	HotRestartCheckTimeout = 2 * time.Second
	// HotRestartCheckInterval is the interval between hot restart checks
	HotRestartCheckInterval = 100 * time.Millisecond
	// SessionRebuildInterval is the interval for session rebuilding
	SessionRebuildInterval = time.Second * 60
)

// Network constants
const (
	// UnixNetwork is the network type for Unix domain sockets
	UnixNetwork = "unix"
)

// File name and path constants
const (
	// MaxFileNameLength is the maximum length of a file name on Linux
	MaxFileNameLength = 255
	// MaxEpochInfoLength is the maximum length of epoch information in file names
	MaxEpochInfoLength = 48 // 7 + 20 + 1 + 20 (_epoch_ + uint64 + _ + uint64)
	// MaxQueueInfoLength is the maximum length of queue information in file names
	MaxQueueInfoLength = 27 // 7 + 20 (_queue_ + uint64)
	// EpochIDLength is the length of epoch IDs
	EpochIDLength = 8
)
