package main

import "fmt"

func main() {
	nextID := createCounter()

	fmt.Println(nextID())
	fmt.Println(nextID())
	fmt.Println(nextID())
}

func createCounter() func() int {
	count := 0
	return func() int {
		// 闭包可以记住外层函数里的 count。
		count++
		return count
	}
}
