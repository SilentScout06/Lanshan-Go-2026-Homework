package main

import (
	"fmt"
)

func main() {
	// 从字符串中读取格式化数据
	str := "Lsyu 18"
	var name string
	var age int
	// fmt.Scan(&name, &age)
	n, err := fmt.Sscanf(str, "%s %d", &name, &age)
	if err != nil {
		fmt.Println("读取失败:", err)
	} else {
		fmt.Printf("读取成功,读取了%d个数据\n", n)
		fmt.Printf("name=%s,age=%d\n", name, age)
	}
}
