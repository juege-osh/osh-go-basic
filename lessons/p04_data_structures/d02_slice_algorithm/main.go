package main

import "fmt"

func main() {
	scores := []int{86, 92, 78, 95, 67}
	total := 0
	maxScore := scores[0]
	target := 95
	foundIndex := -1

	// 推荐断点：观察 index、score、total、maxScore、foundIndex 每轮怎么变化。
	for index, score := range scores {
		total += score
		if score > maxScore {
			maxScore = score
		}
		if score == target {
			foundIndex = index
		}
	}

	average := float64(total) / float64(len(scores))
	fmt.Println("总分：", total)
	fmt.Printf("平均分：%.2f\n", average)
	fmt.Println("最高分：", maxScore)
	fmt.Println("目标分数下标：", foundIndex)
}
