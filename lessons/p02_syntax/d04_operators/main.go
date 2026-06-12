package main

import "fmt"

func main() {
	a := 10
	b := 3

	// 先观察 a、b，再逐行看每个表达式的结果。
	fmt.Println("加法：", a+b)
	fmt.Println("取余：", a%b)
	fmt.Println("是否大于：", a > b)

	hasCard := true
	hasBalance := false
	canEnter := hasCard && hasBalance
	canAskHelp := hasCard || hasBalance

	// 逻辑运算符经常用在 if 条件里，调试时可以重点看布尔值变化。
	fmt.Println("可以直接进入：", canEnter)
	fmt.Println("至少可以求助：", canAskHelp)
	fmt.Println("取反：", !hasBalance)
}
