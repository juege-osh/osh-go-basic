package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func main() {
	account := Account{Owner: "小李", Balance: 100}
	account.Deposit(50)

	fmt.Println(account.Summary())
}

func (a Account) Summary() string {
	// 值接收者拿到的是副本，适合只读方法。
	return fmt.Sprintf("%s 的余额是 %d", a.Owner, a.Balance)
}

func (a *Account) Deposit(amount int) {
	// 指针接收者可以修改原对象。调试时观察 Balance 的变化。
	a.Balance += amount
}
