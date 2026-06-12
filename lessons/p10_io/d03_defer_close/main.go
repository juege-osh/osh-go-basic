package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	path := filepath.Join(os.TempDir(), "go-basic-lines.txt")
	_ = os.WriteFile(path, []byte("第一行\n第二行\n"), 0o644)

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("打开文件失败：", err)
		return
	}
	// 打开文件后尽快写 defer Close，避免忘记释放资源。
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println("读取：", scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("扫描文件失败：", err)
	}
}
