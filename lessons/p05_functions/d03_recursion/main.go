package main

import "fmt"

func main() {
	number := 5
	fmt.Printf("%d! = %d\n", number, factorial(number))
}

func factorial(n int) int {
	// 递归必须有结束条件，否则会无限调用自己。
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}
