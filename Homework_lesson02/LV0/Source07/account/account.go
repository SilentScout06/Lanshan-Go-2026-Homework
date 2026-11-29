package account

import (
	"fmt"
)

type Account struct {
	name string
	// 小写 -> 私有，包外不可见,包内可见
	balance int64
}

func New(name string) *Account {
	return &Account{name: name}
}
func (a *Account) Show() {
	fmt.Printf("%s 余额: %d\n", a.name, a.balance)
}
func (a *Account) Deposit(amount int64) {
	// 公开方法
	a.balance += amount
}
func (a *Account) Balance() int64 {
	return a.balance
}

/*
func main() {
	var a *Account = &Account{
		name:    "二等分",
		balance: 0,
	}
	a.Deposit(100)
	fmt.Println("当前余额:", a.Balance()) // OK
	fmt.Println(a.balance, a.name)
}
*/
