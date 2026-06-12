package main

import "fmt"

type ScoreError struct {
	Score int
}

func (e ScoreError) Error() string {
	// 只要实现 Error() string，就满足 Go 内置的 error 接口。
	return fmt.Sprintf("分数必须在 0 到 100 之间，当前是 %d", e.Score)
}

func main() {
	err := validateScore(120)
	// 调试时观察 err 的具体动态类型是 ScoreError。
	if err != nil {
		fmt.Println("校验失败：", err)
		return
	}

	fmt.Println("校验通过")
}

func validateScore(score int) error {
	if score < 0 || score > 100 {
		return ScoreError{Score: score}
	}
	return nil
}
