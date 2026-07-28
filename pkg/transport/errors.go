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

import "errors"

// Protocol-related errors
var (
	// ErrInvalidVersion indicates a message with an invalid protocol version was received
	ErrInvalidVersion = errors.New("invalid protocol version")

	// ErrInvalidMsgType indicates a message with an invalid type was received
	ErrInvalidMsgType = errors.New("invalid message type")
)

// Session-related errors
var (
	// ErrSessionShutdown indicates the session has been terminated
	ErrSessionShutdown = errors.New("session shutdown")

	// ErrSessionUnhealthy indicates the session is overloaded and temporarily unavailable
	ErrSessionUnhealthy = errors.New("session is unhealthy, please retry later")

	// ErrInHandshakeStage indicates an attempt to use an uninitialized session
	ErrInHandshakeStage = errors.New("session in handshake stage, try again later")
)

// Stream-related errors
var (
	// ErrStreamsExhausted indicates all available stream IDs have been used
	ErrStreamsExhausted = errors.New("streams exhausted")

	// ErrStreamClosed indicates an attempt to use a closed stream
	ErrStreamClosed = errors.New("stream closed")

	// ErrEndOfStream indicates no more data is available on the stream
	ErrEndOfStream = errors.New("end of stream")

	// ErrStreamCallbackExists indicates a duplicate callback registration attempt
	ErrStreamCallbackExists = errors.New("stream callbacks already exist")
)

// I/O related errors
var (
	// ErrTimeout indicates an I/O deadline was reached
	ErrTimeout = errors.New("i/o deadline reached")

	// ErrConnectionWriteTimeout indicates a write operation timed out
	ErrConnectionWriteTimeout = errors.New("connection write timeout")

	// ErrNotEnoughData indicates a partial read occurred
	ErrNotEnoughData = errors.New("insufficient data in buffer")

	// ErrQueueFull indicates the I/O processing queue is at capacity
	ErrQueueFull = errors.New("i/o queue is full")
)
