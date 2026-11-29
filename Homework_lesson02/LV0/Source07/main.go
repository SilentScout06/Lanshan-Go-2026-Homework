package main

import (
	"Source07/account"
	"fmt"
)

func main() {
	a := account.New("Lsyu")
	a.Deposit(100)
	fmt.Println("当前余额:", a.Balance()) // OK
	a.Show()
	// fmt.Println(a.balance, a.name) // fail,a.balance undefined
}
