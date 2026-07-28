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
	"errors"

	"github.com/srediag/plugin-shm/pkg/transport"
)

// Internal errors that map to public errors
var (
	errInvalidVersion         = transport.ErrInvalidVersion
	errInvalidMsgType         = transport.ErrInvalidMsgType
	errSessionShutdown        = transport.ErrSessionShutdown
	errSessionUnhealthy       = transport.ErrSessionUnhealthy
	errInHandshakeStage       = transport.ErrInHandshakeStage
	errStreamsExhausted       = transport.ErrStreamsExhausted
	errStreamClosed           = transport.ErrStreamClosed
	errEndOfStream            = transport.ErrEndOfStream
	errStreamCallbackExists   = transport.ErrStreamCallbackExists
	errTimeout                = transport.ErrTimeout
	errConnectionWriteTimeout = transport.ErrConnectionWriteTimeout
	errNotEnoughData          = transport.ErrNotEnoughData
	errQueueFull              = transport.ErrQueueFull
)

// Additional internal-only errors
var (
	errQueueEmpty = errors.New("the io queue is empty")
)
