package main

import (
	"fmt"
	"os"
	"os/exec"
)

// main 是一个不带构建标签的启动器，供 `go run ./cmd/run` 一键运行 Wails 应用。
func main() {
	cmd := exec.Command("go", "run", "-tags", "production", ".")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "启动失败:", err)
		os.Exit(1)
	}
}
