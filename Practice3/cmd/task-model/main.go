package main

import "fmt"

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority int
}

func (t Task) Summary() string {
	// TODO: верните "#ID Название [статус], приоритет N".
	return fmt.Sprintf("#%d %s [%s], приоритет %d", t.ID, t.Title, t.Status, t.Priority)

}

func (t *Task) Complete() {
	// TODO: присвойте статус done исходной задаче.
	t.Status = "done"
}

func (t *Task) SetPriority(priority int) bool {
	// TODO: проверьте диапазон 1–3, при ошибке объект не менять.
	if t.Priority >= 1 && t.Priority <= 3 {
		t.Priority = priority
		return true
	}
	return false
}

func findTaskByID(tasks []Task, id int) *Task {
	// TODO: верните &tasks[i] при совпадении, иначе nil.
	for i := range len(tasks) {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

func tasksByStatus(tasks []Task, status string) []Task {
	arr := []Task{}
	for _, t := range tasks {
		if t.Status == status {
			arr = append(arr, t)
		}
	}
	return arr
}

func main() {
	tasks := []Task{
		{ID: 1, Title: "Установить Go", Status: "done", Priority: 1},
		{ID: 2, Title: "Освоить функции", Status: "in_progress", Priority: 2},
		{ID: 3, Title: "Изучить структуры", Status: "new", Priority: 3},
		{ID: 4, Title: "Дополнительная функция", Status: "done", Priority: 1},
	}
	// TODO: найдите ID=2, завершите и установите приоритет 3.
	// TODO: посчитайте завершённые задачи.
	for _, task := range tasks {
		fmt.Println(task.Summary())
	}

	adr := findTaskByID(tasks, 2)
	if adr != nil {
		adr.Complete()
		adr.SetPriority(3)
	}
	cnt := 0
	for _, task_done := range tasks {
		if task_done.Status == "done" {
			cnt++
		}
	}

	fmt.Print(tasksByStatus(tasks, "done"))

	fmt.Printf("Количество завершённых задач: %d\n", cnt)
	if findTaskByID(tasks, 99) == nil {
		fmt.Println("Задача не найдена")
	}
}
