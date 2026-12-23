package main

import "fmt"

// statusLabel превращает код статуса в понятную человеку подпись.
func statusLabel(status string) string {
	switch status {
	case "new":
		return "Новая"
	case "in_progress":
		return "В работе"
	case "done":
		return "Завершена"
	default:
		return "Неизвестный статус"
	}

	// TODO: обработайте new, in_progress, done через switch.
	// TODO: предусмотрите ветку default для незнакомого статуса.
}

// countStatus считает количество элементов с заданным статусом.
func countStatus(statuses []string, target string) int {
	cnt := 0
	for _, status := range statuses {
		if status == target {
			cnt++
		}
	}
	return cnt
	// TODO: пройдите по срезу через for range.
	// TODO: сравните каждый элемент с target и верните счётчик.
}

func main() {
	statuses := []string{"new", "in_progress", "done", "done"}
	// TODO: добавьте ещё один статус new через append.
	statuses = append(statuses, "new")

	fmt.Printf("Задач всего: %d\n", len(statuses))
	for i, status := range statuses {
		fmt.Printf("%d. %s\n", i+1, statusLabel(status))
	}
	fmt.Printf("Завершено: %d\n", countStatus(statuses, "done"))

	counts := make(map[string]int)
	for _, stat := range statuses {
		counts[stat]++
	}
	fmt.Printf("Статистика: new=%d, in_progress=%d, done=%d\n", counts["new"], counts["in_progress"], counts["done"])
	// TODO: создайте map[string]int для подсчёта статусов.
	// TODO: выведите new, in_progress, done в фиксированном порядке.

	fmt.Printf("Индекс первой указанной задачи (%s): %d\n", "done", findStatus(statuses, "done"))
	fmt.Printf("Процент выполненных задач: %f", completionPercent(statuses))
}

func findStatus(statuses []string, target string) int {
	for i, stat := range statuses {
		if stat == target {
			return i
		}
	}
	return -1
}

func completionPercent(statuses []string) float64 {
	cnt_done := 0
	for _, stat := range statuses {
		if stat == "done" {
			cnt_done++
		}
	}
	return 100 * float64(cnt_done) / float64(len(statuses))
}
