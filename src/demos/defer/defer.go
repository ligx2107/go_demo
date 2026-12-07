package main

import (
	dd "demos/defer/demos"
	"fmt"
)

func main() {
	// defer
	fmt.Println("-------------defer--------------")
	dd.DeferFunc()
	dd.DeferReturnFunc()
	dd.DeferClosure()
}
