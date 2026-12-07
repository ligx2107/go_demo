package main

import (
	"demos/errors/demos"
	"fmt"
)

func main() {
	// error
	fmt.Println("-------------error--------------")
	demos.TestErrorHandle()
	demos.TestPanic()
}
