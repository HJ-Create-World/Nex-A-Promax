package main

import (
	"fmt"
	"os"
	"github.com/zalando/go-keyring"
)

func main() {
	switch os.Args[1] {
case "set":
	if err := keyring.Set("nex-a-promax", os.Args[2], os.Args[3]); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println("set ok")
case "get":
	v, err := keyring.Get("nex-a-promax", os.Args[2])
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(v)
case "del":
	_ = keyring.Delete("nex-a-promax", os.Args[2])
	fmt.Println("del ok")
	}
}