package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hj/nex-a-promax/internal/approval"
)

func main() {
	h, _ := os.UserHomeDir()
	path := filepath.Join(h, ".nex-a-promax", "hooks.json")
	in, err := approval.NewInterceptor(path, nil)
	if err != nil {
		fmt.Println("NewInterceptor err:", err)
		return
	}
	fmt.Println("rules:", len(in.Rules()))
}