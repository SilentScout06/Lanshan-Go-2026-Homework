// 面向对象思想，OOP 1
// 用**结构体**承载状态，用**方法**定义行为，用**接口**抽象能力
package main

import (
	"fmt"
)

type User struct {
	Name  string
	Age   int32
	Info  string
	Email string
}
type UserManager struct{}

func (m UserManager) Add(u User) {
	fmt.Println("添加用户:", u.Name, u.Age, u.Info, u.Email)
}
func (m UserManager) Update(u *User, newInfo string, newEmail string) {
	u.Info = newInfo
	u.Email = newEmail
	fmt.Println("更新用户:", u.Name, "→", u.Info, u.Email)
}
func (m UserManager) Delete(u User) {
	fmt.Println("删除用户:", u.Name)
}
func main() {
	manager := UserManager{}
	user := User{
		Name:  "Andy",
		Age:   18,
		Info:  "鸡你太美",
		Email: "Andy@email",
	}
	manager.Add(user)
	manager.Update(&user, "真的是你呀", "Andy_2@email")
	manager.Delete(user)
}
