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

import (
	"fmt"
	"io"
	"syscall"
	"time"

	"github.com/srediag/plugin-shm/pkg/transport"
)

// blockIO implements the BlockIO interface
type blockIO struct {
	fd      int
	config  transport.BlockIOConfig
	timeout time.Duration
}

// NewBlockIO creates a new BlockIO instance
func NewBlockIO(fd int, config transport.BlockIOConfig) transport.BlockIO {
	return &blockIO{
		fd:     fd,
		config: config,
	}
}

func (b *blockIO) ReadFull(data []byte) error {
	readSize := 0
	for readSize < len(data) {
		n, err := syscall.Read(b.fd, data[readSize:])
		if err != nil {
			return fmt.Errorf("ReadFull failed, had readSize:%d reason:%s", readSize, err.Error())
		}
		readSize += n
		if n == 0 {
			return io.EOF
		}
	}
	return nil
}

func (b *blockIO) WriteFull(data []byte) error {
	written := 0
	for written < len(data) {
		n, err := syscall.Write(b.fd, data[written:])
		if err != nil {
			return err
		}
		written += n
	}
	return nil
}

func (b *blockIO) SendFileDescriptor(fd int) error {
	rights := syscall.UnixRights(fd)
	return syscall.Sendmsg(b.fd, nil, rights, nil, 0)
}

func (b *blockIO) ReadFileDescriptor() (fd int, err error) {
	oob := make([]byte, syscall.CmsgSpace(4))
	_, oobn, _, _, err := syscall.Recvmsg(b.fd, nil, oob, 0)
	if err != nil {
		return 0, err
	}

	msgs, err := syscall.ParseSocketControlMessage(oob[:oobn])
	if err != nil {
		return 0, err
	}

	fds, err := syscall.ParseUnixRights(&msgs[0])
	if err != nil {
		return 0, err
	}

	if len(fds) != 1 {
		return 0, fmt.Errorf("expected 1 file descriptor, got %d", len(fds))
	}

	return fds[0], nil
}
