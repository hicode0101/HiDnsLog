package logger

import (
	"path"

	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	hlogs *zap.Logger
)

func init() {

	fileConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     CustomTimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder, //
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeName:     zapcore.FullNameEncoder,
	}

	debugFileHook := lumberjack.Logger{
		//Filename:   path.Join("logs", time.Now().Format("2006-01-02")+".log"), // 日志文件路径
		Filename:   path.Join("logs", "http.log"), // 日志文件路径
		MaxSize:    1024,                          // 每个日志文件保存的最大尺寸 单位：M
		MaxBackups: 10,                            // 日志文件最多保存多少个备份
		MaxAge:     7,                             // 文件最多保存多少天
		Compress:   false,                         // 是否压缩
		LocalTime:  true,
	}

	lowLevel := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		return lvl >= zapcore.DebugLevel
	})

	httpFileCore := zapcore.NewCore(
		zapcore.NewConsoleEncoder(fileConfig),                        // 编码器配置
		zapcore.NewMultiWriteSyncer(zapcore.AddSync(&debugFileHook)), // 打印到控制台和文件
		lowLevel, // 日志级别
	)

	coreGroup := zapcore.NewTee(httpFileCore)

	// 记录 对应源码文件及行号
	caller := zap.AddCaller()

	// 开启开发模式，会记录 DPanic-level
	development := zap.Development()

	trace := zap.AddStacktrace(zap.ErrorLevel)

	// 设置初始化字段
	filed := zap.Fields()

	hlogs = zap.New(coreGroup, caller, trace, development, filed, zap.AddCallerSkip(1))

}

func HttpDebug(f interface{}, v ...interface{}) {

	hlogs.Debug(getFormatMsg(f, v...))
}

func HttpInfo(f interface{}, v ...interface{}) {

	hlogs.Info(getFormatMsg(f, v...))
}

func HttpWarn(f interface{}, v ...interface{}) {

	hlogs.Warn(getFormatMsg(f, v...))
}

func HttpError(msg string, e error) {

	hlogs.Error(msg, zap.Error(e))
}

func HttpErrorMsg(f interface{}, v ...interface{}) {

	hlogs.Error(getFormatMsg(f, v...))
}
