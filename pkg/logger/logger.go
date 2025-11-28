package logger

import (
	"os"
	"runtime"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Level represents the logging level
type Level string

const (
	Trace Level = "TRACE"
	Debug Level = "DEBUG"
	Info  Level = "INFO"
	Warn  Level = "WARN"
	Error Level = "ERROR"
)

// Category represents the log category
type Category string

const (
	CategorySystem Category = "SYSTEM"
	CategoryAPI    Category = "API"
)

var log *zap.Logger

// Init initializes the logger
func Init() {
	config := zap.NewProductionEncoderConfig()
	config.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncodeLevel = zapcore.CapitalLevelEncoder

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(config),
		zapcore.AddSync(os.Stdout),
		zapcore.DebugLevel, // Default to Debug, can be configured
	)

	log = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
}

// GetLogger returns the raw zap logger
func GetLogger() *zap.Logger {
	return log
}

// Log logs a message with the given level, category, and fields
func Log(level Level, category Category, msg string, fields ...zap.Field) {
	if log == nil {
		Init()
	}

	// Add category field
	fields = append(fields, zap.String("category", string(category)))

	// Add caller info manually if needed, but zap.AddCaller() handles it mostly.
	// However, user asked for "which file, which function, which line".
	// Zap's caller is usually enough, but let's ensure we get the right depth.
	// We might need to adjust AddCallerSkip if we wrap it too much.

	// For function name, Zap's caller doesn't always give the function name clearly in the JSON,
	// it gives the caller file and line.
	// Let's add function name explicitly.
	pc, file, line, ok := runtime.Caller(1)
	if ok {
		fn := runtime.FuncForPC(pc)
		fields = append(fields, zap.String("func", fn.Name()))
		fields = append(fields, zap.String("file", file))
		fields = append(fields, zap.Int("line", line))
	}

	switch level {
	case Trace:
		// Zap doesn't have Trace, mapping to Debug
		log.Debug(msg, fields...)
	case Debug:
		log.Debug(msg, fields...)
	case Info:
		log.Info(msg, fields...)
	case Warn:
		log.Warn(msg, fields...)
	case Error:
		log.Error(msg, fields...)
	}
}

// Helper functions for easier usage

func InfoSystem(msg string, fields ...zap.Field) {
	Log(Info, CategorySystem, msg, fields...)
}

func ErrorSystem(msg string, err error, fields ...zap.Field) {
	fields = append(fields, zap.Error(err))
	Log(Error, CategorySystem, msg, fields...)
}

func InfoAPI(msg string, fields ...zap.Field) {
	Log(Info, CategoryAPI, msg, fields...)
}

func ErrorAPI(msg string, err error, fields ...zap.Field) {
	fields = append(fields, zap.Error(err))
	Log(Error, CategoryAPI, msg, fields...)
}
