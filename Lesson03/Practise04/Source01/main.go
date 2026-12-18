package main

import (
	"bufio"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	// 读一整行,创建带缓冲的读取器
	line, err := reader.ReadString('\n')
	// 读取直到遇到分隔符，返回值包含分隔符,像getline(cin,reader)的效果?
	if err != nil {
		panic(err)
	}
	println(line)
}
