# Common Package

This package provides a default implementation of the logging interface defined in `pkg/common`. It implements a colored console logger with support for different log levels and location information.

## Features

- Multiple log levels (TRACE, DEBUG, INFO, WARN, ERROR)
- Colored output for different log levels
- File and line number information
- Configurable output destination
- Support for named loggers
- Timestamp in logs

## Usage

```go
import (
    "os"
    "github.com/srediag/plugin-shm/internal/logging"
    "github.com/srediag/plugin-shm/pkg/common"
)

// Create a new logger
logger := logging.NewLogger(common.LoggerConfig{
    Name:      "MyComponent",
    Output:    os.Stdout,
    Level:     common.LevelInfo,
    CallDepth: 3,
})

// Use the logger
logger.Info("Starting component...")
logger.Debugf("Processing item %d", itemID)
logger.Error(err)
```

## Log Levels

The logger supports the following log levels in order of verbosity:

1. TRACE - Most verbose, for detailed tracing of program execution
2. DEBUG - Debugging information
3. INFO - General operational information
4. WARN - Warning messages for potentially harmful situations
5. ERROR - Error messages for serious problems

Messages below the configured level will not be output.

## Output Format

Log messages are formatted as follows:

```text
[LEVEL] TIMESTAMP FILE:LINE [LOGGER_NAME] MESSAGE
```

Example:

```text
[INFO] 2024-03-20 15:04:05.123456 main.go:42 [MyComponent] Server started on port 8080
```

## Color Coding

- TRACE - Magenta
- DEBUG - Green
- INFO - Blue
- WARN - Yellow
- ERROR - Red

## Implementation Details

The logger uses runtime.Caller to obtain the file and line information for each log message. This provides valuable context for debugging but has a small performance impact. The CallDepth parameter can be adjusted if the logger is wrapped by other functions.
