package main

import (
	"fmt"
)

type Notifier interface {
	Notify(msg string)
}

// 不同类型实现接口
type Email struct{}

func (Email) Notify(msg string) {
	fmt.Println("Email: ", msg)
}

type SMS struct{}

func (SMS) Notify(msg string) {
	fmt.Println("SMS: ", msg)
}

// 接口参数实现多态
func Send(n Notifier, msg string) {
	n.Notify(msg)
}
func main() {
	var e Email
	var s SMS
	Send(e, "Welcome")
	Send(s, "Update notification")
}
