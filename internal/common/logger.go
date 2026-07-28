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

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/srediag/plugin-shm/pkg/common"
)

// Color codes for different log levels
const (
	colorMagenta = "\x1b[95m" // Trace
	colorGreen   = "\x1b[92m" // Debug
	colorBlue    = "\x1b[94m" // Info
	colorYellow  = "\x1b[93m" // Warn
	colorRed     = "\x1b[91m" // Error
	colorReset   = "\x1b[0m"
)

var (
	colors = []string{
		colorMagenta,
		colorGreen,
		colorBlue,
		colorYellow,
		colorRed,
	}

	levelNames = []string{
		"TRACE",
		"DEBUG",
		"INFO",
		"WARN",
		"ERROR",
	}
)

// DefaultLogger implements the common.Logger interface
type DefaultLogger struct {
	name      string
	out       io.Writer
	level     common.LogLevel
	callDepth int
}

// NewLogger creates a new DefaultLogger instance
func NewLogger(cfg common.LoggerConfig) *DefaultLogger {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}
	if cfg.CallDepth == 0 {
		cfg.CallDepth = 3
	}
	return &DefaultLogger{
		name:      cfg.Name,
		out:       cfg.Output,
		level:     cfg.Level,
		callDepth: cfg.CallDepth,
	}
}

func (l *DefaultLogger) Error(v interface{}) { l.log(common.LevelError, v) }
func (l *DefaultLogger) Errorf(format string, args ...interface{}) {
	l.logf(common.LevelError, format, args...)
}
func (l *DefaultLogger) Warn(v interface{}) { l.log(common.LevelWarn, v) }
func (l *DefaultLogger) Warnf(format string, args ...interface{}) {
	l.logf(common.LevelWarn, format, args...)
}
func (l *DefaultLogger) Info(v interface{}) { l.log(common.LevelInfo, v) }
func (l *DefaultLogger) Infof(format string, args ...interface{}) {
	l.logf(common.LevelInfo, format, args...)
}
func (l *DefaultLogger) Debug(v interface{}) { l.log(common.LevelDebug, v) }
func (l *DefaultLogger) Debugf(format string, args ...interface{}) {
	l.logf(common.LevelDebug, format, args...)
}
func (l *DefaultLogger) Trace(v interface{}) { l.log(common.LevelTrace, v) }
func (l *DefaultLogger) Tracef(format string, args ...interface{}) {
	l.logf(common.LevelTrace, format, args...)
}

func (l *DefaultLogger) log(level common.LogLevel, v interface{}) {
	if level < l.level {
		return
	}
	_, _ = fmt.Fprintln(l.out, l.prefix(level), v, colorReset)
}

func (l *DefaultLogger) logf(level common.LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}
	_, _ = fmt.Fprintf(l.out, l.prefix(level)+format+colorReset+"\n", args...)
}

func (l *DefaultLogger) prefix(level common.LogLevel) string {
	var buffer [64]byte
	buf := bytes.NewBuffer(buffer[:0])
	buf.WriteString(colors[level])
	buf.WriteString(levelNames[level])
	buf.WriteByte(' ')
	buf.WriteString(time.Now().Format("2006-01-02 15:04:05.999999"))
	buf.WriteByte(' ')
	buf.WriteString(l.location())
	if l.name != "" {
		buf.WriteByte(' ')
		buf.WriteString(l.name)
	}
	buf.WriteByte(' ')
	return buf.String()
}

func (l *DefaultLogger) location() string {
	_, file, line, ok := runtime.Caller(l.callDepth)
	if !ok {
		return "???:0"
	}
	return filepath.Base(file) + ":" + strconv.Itoa(line)
}
