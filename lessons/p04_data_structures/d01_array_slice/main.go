package main

import "fmt"

func main() {
	numbers := [3]int{10, 20, 30}
	scores := []int{86, 92, 78}

	// 数组长度是类型的一部分；切片更常用，可以追加元素。
	scores = append(scores, 95)

	fmt.Println("数组：", numbers)
	fmt.Println("切片：", scores)

	for index, score := range scores {
		fmt.Printf("第 %d 个分数：%d\n", index, score)
	}
}
