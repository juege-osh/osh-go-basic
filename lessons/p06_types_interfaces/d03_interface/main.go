package main

import "fmt"

type Payment interface {
	Pay(amount int) string
}

type CashPayment struct{}

type CardPayment struct {
	CardNo string
}

func main() {
	payments := []Payment{
		CashPayment{},
		CardPayment{CardNo: "1234"},
	}

	// 接口让不同类型用同一套调用方式。调试时 Step Into 看具体进入哪个 Pay。
	for _, payment := range payments {
		fmt.Println(checkout(payment, 100))
	}
}

func checkout(payment Payment, amount int) string {
	return payment.Pay(amount)
}

func (CashPayment) Pay(amount int) string {
	return fmt.Sprintf("现金支付 %d 元", amount)
}

func (c CardPayment) Pay(amount int) string {
	return fmt.Sprintf("银行卡 %s 支付 %d 元", c.CardNo, amount)
}
