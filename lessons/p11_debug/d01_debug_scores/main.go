package main

import "fmt"

func main() {
	scores := []int{86, 59, 92, 73, 48}
	total := 0
	passedCount := 0

	for index, score := range scores {
		total += score

		// 推荐断点：在下一行打断点，然后 Step Into 进入 isPassed。
		passed := isPassed(score)
		grade := gradeOf(score)

		if passed {
			passedCount++
		}

		fmt.Printf("index=%d score=%d passed=%t grade=%s\n", index, score, passed, grade)
	}

	average := calculateAverage(total, len(scores))
	fmt.Printf("总分=%d 平均分=%.2f 及格人数=%d\n", total, average, passedCount)
}

func isPassed(score int) bool {
	return score >= 60
}

func gradeOf(score int) string {
	if score >= 90 {
		return "A"
	}
	if score >= 80 {
		return "B"
	}
	if score >= 60 {
		return "C"
	}
	return "D"
}

func calculateAverage(total int, count int) float64 {
	if count == 0 {
		return 0
	}
	return float64(total) / float64(count)
}
