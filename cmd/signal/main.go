package main

import "fmt"

func main() {
	done := make(chan struct{})

	go func() {
		fmt.Println("worker: work completed")
		close(done)
	}()

	<-done

	fmt.Println("main: exits after worker")
}
