package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func readLogLine() (string, error) {
	fmt.Println("请输入日志（格式：级别,内容,状态码）：")

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("读取日志失败：%w", err)
	}
	return strings.TrimSpace(line), nil
	// reader.ReadString('\n')` 的返回值包含换行符
	// 交给 `strings.TrimSpace` 去掉
}
func main() {
	line, _ := readLogLine()
	fmt.Println(line)
}
