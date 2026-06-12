package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	email := "student@example.com"

	// 简单判断优先用 strings 包，语义直接、容易调试。
	fmt.Println("包含 @：", strings.Contains(email, "@"))
	fmt.Println("后缀正确：", strings.HasSuffix(email, ".com"))

	// 正则适合格式规则较复杂的场景，初学时先看 MatchString 的 true/false。
	pattern := regexp.MustCompile(`^[\w.-]+@[\w.-]+\.[a-zA-Z]{2,}$`)
	fmt.Println("邮箱格式：", pattern.MatchString(email))
}
