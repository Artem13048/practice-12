package main

import "fmt"

func main() {
	release := make(chan struct{})
	go func() {
		<-release
		fmt.Println("worker: this line cannot run")
	}()
	// Deliberately never release the worker. Returning from main exits the process.
	fmt.Println("main: exits without a worker result")
}
