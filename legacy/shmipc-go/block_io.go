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

package shmipc_go

import (
	"github.com/srediag/plugin-shm/pkg/transport"
)

// BlockReadFull is a compatibility function for legacy code
// Deprecated: Use transport.BlockIO interface instead
func BlockReadFull(fd int, data []byte) error {
	bio := transport.NewBlockIO(fd, transport.BlockIOConfig{})
	return bio.ReadFull(data)
}

// BlockWriteFull is a compatibility function for legacy code
// Deprecated: Use transport.BlockIO interface instead
func BlockWriteFull(fd int, data []byte) error {
	bio := transport.NewBlockIO(fd, transport.BlockIOConfig{})
	return bio.WriteFull(data)
}

// SendFd is a compatibility function for legacy code
// Deprecated: Use transport.BlockIO interface instead
func SendFd(fd int, targetFd int) error {
	bio := transport.NewBlockIO(fd, transport.BlockIOConfig{})
	return bio.SendFileDescriptor(targetFd)
}

// BlockReadOutOfBoundForFd is a compatibility function for legacy code
// Deprecated: Use transport.BlockIO interface instead
func BlockReadOutOfBoundForFd(fd int) (int, error) {
	bio := transport.NewBlockIO(fd, transport.BlockIOConfig{})
	return bio.ReadFileDescriptor()
}
