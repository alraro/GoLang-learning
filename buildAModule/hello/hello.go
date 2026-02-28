package main

import (
	"fmt"
	"example.com/greetings"
)

func main() {
	message := greetings.Hello("Alfonso")
	fmt.Println(message)
}