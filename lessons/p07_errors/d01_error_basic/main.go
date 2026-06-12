package main

import (
	"errors"
	"fmt"
)

func main() {
	result, err := divide(10, 0)
	// Go 的常见写法是先判断 err，再使用真正的结果。
	if err != nil {
		fmt.Println("计算失败：", err)
		return
	}

	fmt.Println("计算结果：", result)
}

func divide(a int, b int) (int, error) {
	if b == 0 {
		// 失败时返回零值和 error；成功时返回结果和 nil。
		return 0, errors.New("除数不能为 0")
	}
	return a / b, nil
}
