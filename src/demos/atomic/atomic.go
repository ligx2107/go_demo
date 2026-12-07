package main

import (
	atomicdemo "demos/atomic/demos"
	"fmt"
)

func main() {
	// atomic
	fmt.Println("-------------atomic---------------")
	atomicdemo.TestAtomic()
}
