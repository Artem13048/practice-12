package summary

import "testing"

func TestCount(t *testing.T) {
	input := []Task{
		{1, "new"},
		{2, "done"},
		{3, "new"},
		{4, "unknown"},
	}

	want := Counts{
		New:   2,
		Done:  1,
		Other: 1,
	}

	for _, workers := range []int{-1, 0, 1, 2, 12} {
		got := Count(input, workers)

		if got != want {
			t.Errorf(
				"workers=%d: got %+v; want %+v",
				workers,
				got,
				want,
			)
		}
	}

	if got := Count(nil, 3); got != (Counts{}) {
		t.Errorf("empty input: %+v", got)
	}
}

// Дополнительный тест со 100 задачами
func TestCountLargeInput(t *testing.T) {
	tasks := make([]Task, 0, 100)

	statuses := []string{
		"new",
		"done",
		"unknown",
	}

	// Создание 100 задач
	for i := 0; i < 100; i++ {
		tasks = append(tasks, Task{
			ID:     i + 1,
			Status: statuses[i%len(statuses)],
		})
	}

	// Последовательный подсчёт ожидаемых значений
	var expected Counts

	for _, task := range tasks {
		switch task.Status {
		case "new":
			expected.New++

		case "done":
			expected.Done++

		default:
			expected.Other++
		}
	}

	// Проверка с разным количеством рабочих
	for _, workers := range []int{1, 5} {
		result := Count(tasks, workers)

		if result != expected {
			t.Errorf(
				"workers=%d: got %+v; want %+v",
				workers,
				result,
				expected,
			)
		}
	}
}
