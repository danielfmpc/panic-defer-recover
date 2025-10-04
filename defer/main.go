package main

import "fmt"

func foo() {
	fmt.Println("Foo")
}

func bar() {
	fmt.Println("Bar")
}

func main() {
	defer foo()
	bar()
}
