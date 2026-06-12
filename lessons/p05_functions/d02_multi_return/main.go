package main

import "fmt"

func main() {
	quotient, remainder := divide(10, 3)
	fmt.Println("商：", quotient)
	fmt.Println("余数：", remainder)

	// Go 常用多返回值表达“结果 + 额外信息”，后面错误处理也会这样写。
	min, max := minMax([]int{86, 92, 78})
	fmt.Println("最小值：", min)
	fmt.Println("最大值：", max)
}

func divide(a int, b int) (int, int) {
	return a / b, a % b
}

func minMax(numbers []int) (min int, max int) {
	min = numbers[0]
	max = numbers[0]
	// 推荐断点：观察 min 和 max 在循环中如何被更新。
	for _, number := range numbers {
		if number < min {
			min = number
		}
		if number > max {
			max = number
		}
	}
	return min, max
}
