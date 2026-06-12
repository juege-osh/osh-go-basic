package main

import "fmt"

type Contact struct {
	Phone string
	Email string
}

type Teacher struct {
	Name string
	Contact
}

func main() {
	teacher := Teacher{
		Name: "王老师",
		Contact: Contact{
			Phone: "13800000000",
			Email: "teacher@example.com",
		},
	}

	// Go 用结构体组合复用字段和方法，不使用 Java 式继承。
	fmt.Println(teacher.Name)
	fmt.Println(teacher.Phone)
	fmt.Println(teacher.Email)
}
