package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Create("output.txt")
	if err != nil {
		fmt.Println("文件创建失败", err)
		return
	}
	defer file.Close()

	name, age := "Lsyu", 18
	_, err = fmt.Fprintf(file, "我的名字: %s ,今年 %d 岁", name, age)
	if err != nil {
		fmt.Println("写入文件失败", err)
		return
	}
	fmt.Println("写入文件成功")
}
