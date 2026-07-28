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

package transport

import (
	"os"
	"sync"

	"github.com/srediag/plugin-shm/pkg/transport"
)

// dispatcherImpl is a concrete implementation of EventDispatcher.
type dispatcherImpl struct {
	// internal state, e.g., event loop, connection map, etc.
	initOnce sync.Once
	// ... other fields as needed
}

func NewEventDispatcher() transport.EventDispatcher {
	return &dispatcherImpl{}
}

func (d *dispatcherImpl) RunLoop() error {
	// TODO: Implement event loop logic
	return nil
}

func (d *dispatcherImpl) NewConnection(connFd *os.File) transport.EventConn {
	// TODO: Implement connection creation logic
	return nil
}

func (d *dispatcherImpl) Shutdown() error {
	// TODO: Implement shutdown logic
	return nil
}

func (d *dispatcherImpl) Post(f func()) {
	// TODO: Implement post logic (e.g., schedule function in event loop)
}
