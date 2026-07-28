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

import "io"

// LogLevel represents the severity level for logging
type LogLevel int

const (
	// LevelTrace is the most verbose logging level
	LevelTrace LogLevel = iota
	// LevelDebug is for detailed debugging information
	LevelDebug
	// LevelInfo is for general operational information
	LevelInfo
	// LevelWarn is for warning messages
	LevelWarn
	// LevelError is for error messages
	LevelError
	// LevelNoPrint disables all logging
	LevelNoPrint
)

// Logger defines the interface for logging operations
type Logger interface {
	// Error logs an error message
	Error(v interface{})
	// Errorf logs a formatted error message
	Errorf(format string, args ...interface{})
	// Warn logs a warning message
	Warn(v interface{})
	// Warnf logs a formatted warning message
	Warnf(format string, args ...interface{})
	// Info logs an informational message
	Info(v interface{})
	// Infof logs a formatted informational message
	Infof(format string, args ...interface{})
	// Debug logs a debug message
	Debug(v interface{})
	// Debugf logs a formatted debug message
	Debugf(format string, args ...interface{})
	// Trace logs a trace message
	Trace(v interface{})
	// Tracef logs a formatted trace message
	Tracef(format string, args ...interface{})
}

// LoggerConfig holds configuration for creating a new logger
type LoggerConfig struct {
	// Name is the identifier for the logger
	Name string
	// Output is where log messages will be written
	Output io.Writer
	// Level is the minimum severity level to log
	Level LogLevel
	// CallDepth is the number of stack frames to skip when logging
	CallDepth int
}
