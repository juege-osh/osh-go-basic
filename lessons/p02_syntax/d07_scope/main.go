package main

import "fmt"

func main() {
	message := "外层变量"
	fmt.Println(message)

	if true {
		message := "内层变量"
		fmt.Println(message)
	}

	// 这里又回到外层变量。调试时观察两个 message 的值。
	fmt.Println(message)
}
