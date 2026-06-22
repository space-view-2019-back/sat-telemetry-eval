package log

// log.go - 日志
// 统一日志输出

import (
	"fmt"
	"log"
	"os"
	"strings"

	"sat-telemetry-eval/backend/internal/platform/config"
)

var Logger *log.Logger

// InitLogger 初始化日志
func InitLogger() {
	cfg := config.GetConfig().Log
	
	var output *os.File
	var err error
	
	// 根据配置决定日志输出目标
	switch strings.ToLower(cfg.Output) {
	case "stdout":
		output = os.Stdout
	case "file":
		// 使用默认日志文件路径
		filePath := "logs/app.log"
		
		// 确保日志目录存在
		dir := filePath[:strings.LastIndex(filePath, "/")]
		if dir != "" {
			os.MkdirAll(dir, 0755)
		}
		
		output, err = os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			panic(fmt.Sprintf("打开日志文件失败: %v", err))
		}
	default:
		// 默认输出到 stdout
		output = os.Stdout
	}
	
	// 创建日志器
	// 注意：这里简化了日志格式和级别的处理
	// 实际项目中可以使用更强大的日志库（如 logrus、zap 等）
	prefix := ""
	if strings.ToLower(cfg.Level) != "debug" {
		prefix = ""
	}
	
	Logger = log.New(output, prefix, log.LstdFlags|log.Lshortfile)
	
	fmt.Printf("日志初始化成功，输出: %s, 级别: %s, 格式: %s\n", cfg.Output, cfg.Level, cfg.Format)
}

// Info 信息日志
func Info(format string, v ...interface{}) {
	Logger.Printf("[INFO] "+format, v...)
}

// Error 错误日志
func Error(format string, v ...interface{}) {
	Logger.Printf("[ERROR] "+format, v...)
}

// Warn 警告日志
func Warn(format string, v ...interface{}) {
	Logger.Printf("[WARN] "+format, v...)
}

// WithTrace 带 traceId 的日志
func WithTrace(traceId string) *TraceLogger {
	return &TraceLogger{traceId: traceId}
}

type TraceLogger struct {
	traceId string
}

func (t *TraceLogger) Info(format string, v ...interface{}) {
	Logger.Printf("[INFO] [traceId: %s] "+format, append([]interface{}{t.traceId}, v...)...)
}

func (t *TraceLogger) Error(format string, v ...interface{}) {
	Logger.Printf("[ERROR] [traceId: %s] "+format, append([]interface{}{t.traceId}, v...)...)
}

// Debug 调试日志
func Debug(format string, v ...interface{}) {
	cfg := config.GetConfig().Log
	if strings.ToLower(cfg.Level) == "debug" {
		Logger.Printf("[DEBUG] "+format, v...)
	}
}
