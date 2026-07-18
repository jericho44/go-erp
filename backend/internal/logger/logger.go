package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

// Initialize initializes the global zap logger with specified level and format.
func Initialize(levelStr, format string) {
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(levelStr)); err != nil {
		level = zapcore.InfoLevel
	}

	var encoder zapcore.Encoder
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder // Standard ISO 8601 time

	if format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoderConfig = zap.NewDevelopmentEncoderConfig()
		encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(os.Stdout),
		level,
	)

	Log = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	zap.ReplaceGlobals(Log)
}

// Info logs info level message
func Info(message string, fields ...zap.Field) {
	Log.Info(message, fields...)
}

// Error logs error level message
func Error(message string, fields ...zap.Field) {
	Log.Error(message, fields...)
}

// Debug logs debug level message
func Debug(message string, fields ...zap.Field) {
	Log.Debug(message, fields...)
}

// Fatal logs fatal level message and exits
func Fatal(message string, fields ...zap.Field) {
	Log.Fatal(message, fields...)
}

// Warn logs warn level message
func Warn(message string, fields ...zap.Field) {
	Log.Warn(message, fields...)
}
