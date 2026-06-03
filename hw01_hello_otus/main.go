package main

import (
	"fmt"
	"golang.org/x/example/hello/reverse"
)

func main() {
	message := "Hello, OTUS!"
	reversed_message := reverse.String(message)
	fmt.Println(reversed_message)
}
