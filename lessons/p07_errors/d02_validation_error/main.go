package main

import (
	"errors"
	"fmt"
)

func main() {
	err := register("小王", 16)
	// 适合打断点：修改年龄后，看 err 是 nil 还是具体错误。
	if err != nil {
		fmt.Println("注册失败：", err)
		return
	}

	fmt.Println("注册成功")
}

func register(name string, age int) error {
	// 校验逻辑尽量提前返回，主流程会更清楚。
	if name == "" {
		return errors.New("姓名不能为空")
	}
	if age < 18 {
		return fmt.Errorf("年龄必须至少 18 岁，当前是 %d 岁", age)
	}
	return nil
}
