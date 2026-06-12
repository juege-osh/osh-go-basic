package main

import "fmt"

type Number interface {
	int | int64 | float64
}

func main() {
	// 同一个泛型函数可以处理不同数字类型，避免复制多份 sum。
	fmt.Println(sum([]int{1, 2, 3}))
	fmt.Println(sum([]float64{1.5, 2.5, 3.0}))
}

func sum[T Number](values []T) T {
	var total T
	// total 的类型会跟随调用处的 T 变化。
	for _, value := range values {
		total += value
	}
	return total
}
