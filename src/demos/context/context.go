package main

import (
	"context"
	contextdemo "demos/context/demos"
	"fmt"
	"os"
	"os/signal"
)

func main() {
	// context
	fmt.Println("------------context----------------")
	contextdemo.TestContext()
	contextdemo.TestContextTimeOut()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Kill, os.Interrupt)
	defer cancel()
	<-ctx.Done()
}
