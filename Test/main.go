package main

import "fmt"

type Book struct {
	Name string
}

func main() {
	b1 := Book{"Go"}
	b2 := &Book{"Go"}

	b1.Name = "Rust"
	b2.Name = "Rust"

	fmt.Println(b1) // 值结构修改的是自身
	fmt.Println(b2) // 指针结构修改的是指向的对象
}
