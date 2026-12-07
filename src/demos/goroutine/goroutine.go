package main

import (
	"demos/goroutine/demos"
	"fmt"
)

func main() {
	// goroutine
	fmt.Println("-------------goroutine--------------")
	demos.TestGosched()
	demos.TestGoexit()
	//gr.TestGoroutine()
	demos.TestChannel()
	demos.TestSelect()
}
