package logs

import (
	"gopkg.in/natefinch/lumberjack.v2"
	"io"
	"modexcel/config"
)

func GetLogsWriter() io.Writer {
	return &lumberjack.Logger{
		Filename:   config.GlobalConfig.Log.FileName,   // 日志文件
		MaxSize:    config.GlobalConfig.Log.MaxSize,    // 单文件最大 MB
		MaxBackups: config.GlobalConfig.Log.MaxBackups, // 保留文件数
		MaxAge:     config.GlobalConfig.Log.MaxAge,     // 保留天数
		Compress:   config.GlobalConfig.Log.Compress,   // 是否压缩
	}
}
