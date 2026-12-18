package main

import (
	"fmt"
)

func main() {
	fmt.Println("请输入你的名字和年龄:")
	var name string
	var age int
	if _, err := fmt.Scanf("%s %d", &name, &age); err != nil {
		// 类似于 c++ 中的 cin
		fmt.Println("输入错误，请重新输入", err)
	}

	var sentence string
	fmt.Print("请输入一句话: ")
	if _, err := fmt.Scanln(&sentence); err != nil {
		// 遇到换行符停止
		fmt.Println("输入错误，请重新输入", err)
	}

	fmt.Println("请输入你的名字和年龄:")
	if _,err:= fmt.Scanf("%s %d", &name, &age); err != nil {
		fmt.Println("输入错误，请重新输入", err)
	}
}
