package main

import (
	"fmt"

	"example.com/practice-12-concurrency/internal/summary"
)

func main() {
	tasks := []summary.Task{{ID: 1, Status: "new"}, {ID: 2, Status: "done"}, {ID: 3, Status: "new"}}
	for _, workers := range []int{1, 2} {
		result := summary.Count(tasks, workers)
		fmt.Printf("workers=%d new=%d done=%d other=%d\n", workers, result.New, result.Done, result.Other)
	}
}
