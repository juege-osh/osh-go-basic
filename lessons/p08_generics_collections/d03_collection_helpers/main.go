package main

import "fmt"

func main() {
	scores := []int{86, 92, 78, 92, 67}

	// filter 接收一个函数作为条件，调试时可以 Step Into 进入匿名函数。
	passed := filter(scores, func(score int) bool {
		return score >= 80
	})
	uniqueScores := unique(scores)

	fmt.Println("80 分以上：", passed)
	fmt.Println("去重后：", uniqueScores)
}

func filter(values []int, keep func(int) bool) []int {
	result := make([]int, 0)
	for _, value := range values {
		if keep(value) {
			result = append(result, value)
		}
	}
	return result
}

func unique(values []int) []int {
	seen := map[int]bool{}
	result := make([]int, 0)
	// seen 用来记录已经出现过的数字。
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}
