package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Score int
}

func main() {
	student := Student{Name: "小王", Age: 18, Score: 88}
	// 结构体字段可以通过点号访问和修改。
	student.Score = 92

	fmt.Printf("学生：%+v\n", student)
	fmt.Println("姓名：", student.Name)
}
