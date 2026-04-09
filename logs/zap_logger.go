package logs

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"io"
	"os"
)

func InitLogger(w io.Writer) {
	// 1️⃣ 日志回滚配置
	writer := zapcore.AddSync(w)
	gin.LoggerWithConfig(gin.LoggerConfig{})
	// 2️⃣ 控制台（表格）编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:       "T",
		LevelKey:      "L",
		NameKey:       "N",
		CallerKey:     "C",
		MessageKey:    "M",
		StacktraceKey: "S",

		EncodeLevel:    zapcore.CapitalColorLevelEncoder, // INFO/WARN 带颜色
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05"),
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
	}

	encoder := zapcore.NewConsoleEncoder(encoderConfig)

	// 3️⃣ Core
	//core := zapcore.NewCore(
	//	encoder,
	//	writer,
	//	zap.InfoLevel,
	//)
	core := zapcore.NewTee(
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zap.InfoLevel),
		zapcore.NewCore(
			encoder,
			writer,
			zap.InfoLevel),
	)
	// 4️⃣ 构造 logger
	Logger = zap.New(
		core,
		zap.AddCaller(),                   // 显示调用行号
		zap.AddStacktrace(zap.ErrorLevel), // error 以上打印栈
	)
}

var Logger *zap.Logger
