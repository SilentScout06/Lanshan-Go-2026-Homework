package main

import (
	"fmt"
	"os"
)

func main() {
	/*
		fmt.Fscanf
		从指定的 `io.Reader` 中根据指定格式读取输入
	*/
	file, err := os.Open("data.txt")
	if err != nil {
		fmt.Println("文件打开失败", err)
		return
	}
	defer file.Close()
	var name string
	var age int

	for {
		_, err := fmt.Fscanf(file, "%s %d\n", &name, &age)
		if err != nil {
			break
		}
		fmt.Printf("姓名: %-10s 年龄: %-3d\n", name, age)
	}
}
