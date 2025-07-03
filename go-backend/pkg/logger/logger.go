package logger

import (
	"os"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	Log   *zap.Logger
	Sugar *zap.SugaredLogger
	once  sync.Once
)

func InitLogger(logLevel string, logFile string, development string) {
	once.Do(func() {
		var level zapcore.Level
		switch logLevel {
		case "debug":
			level = zapcore.DebugLevel
		case "info":
			level = zapcore.InfoLevel
		case "warn":
			level = zapcore.WarnLevel
		case "error":
			level = zapcore.ErrorLevel
		default:
			level = zapcore.InfoLevel
		}

		var writeSyncer zapcore.WriteSyncer
		if logFile != "" {
			lumberjackLogger := &lumberjack.Logger{
				Filename:   logFile,
				MaxSize:    100,
				MaxBackups: 5,
				MaxAge:     30,
				Compress:   true,
			}
			writeSyncer = zapcore.AddSync(lumberjackLogger)
		} else {
			writeSyncer = zapcore.AddSync(os.Stdout)
		}

		// 定义日志编码器
		var encoder zapcore.Encoder
		encoderConfig := zap.NewProductionEncoderConfig()
		encoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
		}
		encoderConfig.EncodeDuration = zapcore.MillisDurationEncoder
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

		if development == "true" {
			// 开发环境使用彩色输出
			encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
			encoder = zapcore.NewConsoleEncoder(encoderConfig)
		} else {
			// 生产环境使用 JSON 格式
			encoder = zapcore.NewJSONEncoder(encoderConfig)
		}

		core := zapcore.NewCore(encoder, writeSyncer, level)
		Log = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
		Sugar = Log.Sugar()
		zap.ReplaceGlobals(Log)
	})
}

func Debug(msg string, fileds ...zap.Field) {
	Log.Debug(msg, fileds...)
}

// Info 输出 Info 级别日志
func Info(msg string, fields ...zap.Field) {
	Log.Info(msg, fields...)
}

// Warn 输出 Warn 级别日志
func Warn(msg string, fields ...zap.Field) {
	Log.Warn(msg, fields...)
}

// Error 输出 Error 级别日志
func Error(msg string, fields ...zap.Field) {
	Log.Error(msg, fields...)
}

// Fatal 输出 Fatal 级别日志并退出程序
func Fatal(msg string, fields ...zap.Field) {
	Log.Fatal(msg, fields...)
}

func Debugf(tmp string, args ...interface{}) {
	Sugar.Debugf(tmp, args...)
}

// Infof 输出格式化的 Info 级别日志
func Infof(template string, args ...interface{}) {
	Sugar.Infof(template, args...)
}

// Warnf 输出格式化的 Warn 级别日志
func Warnf(template string, args ...interface{}) {
	Sugar.Warnf(template, args...)
}

// Errorf 输出格式化的 Error 级别日志
func Errorf(template string, args ...interface{}) {
	Sugar.Errorf(template, args...)
}

// Fatalf 输出格式化的 Fatal 级别日志并退出程序
func Fatalf(template string, args ...interface{}) {
	Sugar.Fatalf(template, args...)
}

// With 返回一个添加了结构化上下文的 Logger
func With(fields ...zap.Field) *zap.Logger {
	return Log.With(fields...)
}

// WithFields 返回一个添加了结构化上下文的 SugaredLogger
func WithFields(args ...interface{}) *zap.SugaredLogger {
	return Sugar.With(args...)
}
