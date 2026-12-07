package main

import (
	"demos/pointer/demos"
	"fmt"
)

func main() {
	// pointer
	fmt.Println("-------------pointer--------------")
	ia, ib := 10, 20
	fmt.Println("before swap: ia =", ia, "ib =", ib)
	demos.Swap(&ia, &ib)
	fmt.Println("after swap: ia =", ia, "ib =", ib)
}
