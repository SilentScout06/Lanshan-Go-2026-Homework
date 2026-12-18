package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Entry struct {
	Level   string // 日志级别 INFO / WARN / ERROR
	Content string // 日志正文
	Code    int    // 状态码
}

func parseEntry(line string) (Entry, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 3 {
		return Entry{}, fmt.Errorf("日志格式错误：期望 3 个字段，实际 %d 个", len(parts))
	}
	level := strings.ToUpper(strings.TrimSpace(parts[0]))
	switch level {
	case "INFO", "WARN", "ERROR":
	default:
		return Entry{}, fmt.Errorf("未知的日志级别: %q", parts[0])
	}
	content := strings.TrimSpace(parts[1])
	if content == "" {
		return Entry{}, fmt.Errorf("日志正文不能为空")
	}
	code, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil {
		return Entry{}, fmt.Errorf("状态码 %q 不是合法整数: %w", parts[2], err)
	}
	return Entry{
		Level:   level,
		Content: content,
		Code:    code,
	}, nil

}
func main() {
	aLog := "INFO, 服务器启动成功, 200"
	entry, err := parseEntry(aLog)
	if err != nil {
		fmt.Println("解析日志失败:", err)
		return
	}
	fmt.Printf("解析成功: %+v\n", entry)
}
