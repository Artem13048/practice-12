package summary

import "sync"

type Task struct {
	ID     int
	Status string
}

type Counts struct {
	New   int
	Done  int
	Other int
}

func Count(tasks []Task, workers int) Counts {

	// Проверка пустого среза
	if len(tasks) == 0 {
		return Counts{}
	}

	// Ограничение количества рабочих
	if workers < 1 {
		workers = 1
	}

	if workers > len(tasks) {
		workers = len(tasks)
	}

	// Каналы заданий и результатов
	jobs := make(chan Task)
	results := make(chan string)

	var wg sync.WaitGroup

	wg.Add(workers)

	// Запуск рабочих goroutine
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()

			for job := range jobs {
				results <- job.Status
			}
		}()
	}

	// Отправка заданий
	go func() {
		for _, t := range tasks {
			jobs <- t
		}

		close(jobs)
	}()

	// Ожидание завершения рабочих
	go func() {
		wg.Wait()
		close(results)
	}()

	// Подсчёт результатов
	var counts Counts

	for status := range results {
		switch status {
		case "new":
			counts.New++

		case "done":
			counts.Done++

		default:
			counts.Other++
		}
	}

	return counts
}
