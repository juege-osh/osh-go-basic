package main

import "fmt"

func main() {
	priceCents := 1999
	quantity := 3
	totalCents := priceCents * quantity

	// 金额不要直接依赖 float64 做精确计算。入门阶段可以用“分”这样的整数单位。
	yuan := totalCents / 100
	cents := totalCents % 100

	fmt.Printf("总价：%d.%02d 元\n", yuan, cents)
}
