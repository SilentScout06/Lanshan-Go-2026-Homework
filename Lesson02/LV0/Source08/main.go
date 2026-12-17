// OOP二、组合代替继承
package main

import (
	"fmt"
)

type Info struct {
	Name string
}

func (i *Info) Introduce() {
	fmt.Println("我是", i.Name)
}

type Lanshaner struct {
	Info  // 内嵌结构体 -> 继承 Info 的字段与方法
	Group string
}

func (l *Lanshaner) Work() {
	fmt.Println(l.Name, "正在", l.Group, "工作")
}
func main() {
	kq := Lanshaner{
		Info: Info{
			Name: "Lsyu",
		},
		Group: "Go",
	}
	kq.Introduce()
	kq.Work()
}
