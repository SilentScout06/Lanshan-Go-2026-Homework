package main

import (
	"fmt"
)

func main() {
	a1, err := fmt.Print("a", "b", 1, 2, "\n")
	// 直接输出，不带格式,字符串和字符串之间不加空格，其他情况加空格
	a2, _ := fmt.Println("Hello,", "Go!")
	// 之间统一用空格分隔,输出内容的末尾加一个换行符
	a3, _ := fmt.Printf("我的名字是 %s，我今年 %d 岁。\n", "lsyu", 20)
	fmt.Printf("a1=%d err1=%v\na2=%d\na3=%d\n", a1, err, a2, a3)

	// %v(值的默认格式) and %d(值的类型) :
	m := map[string]int{"a": 1, "b": 2}
	fmt.Printf("map 的值: %v(%%v)\n", m)
	fmt.Printf("map 的值: %+v(%%+v,结构体带字段名)\n", m)
	fmt.Printf("map 的值: %#v(%%#v)\n", m)
	fmt.Printf("map 的类型: %T(%%T)\n", m)

	// 占位符可以带宽度和精度
	fmt.Printf("%5d|%-5d|%05d\n", 42, 42, 42)
}
