package main

import "fmt"

func main() {
	var count int = 10
	var price float64 = 19.99
	var passed bool = true
	var letter rune = '好'
	var emptyName string

	// 未赋值的变量会得到零值：数字是 0，bool 是 false，string 是空字符串。
	fmt.Printf("count=%d\n", count)
	fmt.Printf("price=%.2f\n", price)
	fmt.Printf("passed=%t\n", passed)
	fmt.Printf("letter=%c\n", letter)
	fmt.Printf("emptyName=%q\n", emptyName)
}
