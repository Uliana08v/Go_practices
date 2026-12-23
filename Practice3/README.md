# Практика 3. Структуры, методы и указатели

## Содержание

- [Код программы для задания](#код-программы-для-задания)
- [Запуск и вывод в терминале](#запуск-и-вывод-в-терминале)
- [Дополнительное задание](#дополнительное-задание)
- [Итог](#итог)

## Код программы для задания

В данной практической работе я создала программу для управления задачами. В ней используются структуры, методы и указатели. Также реализованы функции для поиска задач по ID и фильтрации по статусу.

```go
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
```

## Запуск и вывод в терминале

Для проверки работоспособности программы я запустила её через терминал. В результате получила следующий вывод:

```text
go run ./Project_3/cmd/task-model
#1 Установить Go [done], приоритет 1
#2 Освоить функции [in_progress], приоритет 2
#3 Изучить структуры [new], приоритет 3
#4 Дополнительная функция [done], приоритет 1
[{1 Установить Go done 1} {2 Освоить функции done 3} {4 Дополнительная функция done 1}]Количество завершённых задач: 3
Задача не найдена
```

## Дополнительное задание

В качестве дополнительного задания я реализовала функцию `tasksByStatus`, которая позволяет находить все задачи с определённым статусом. Для этого создаётся новый срез, в который добавляются задачи, соответствующие указанному условию.

### Функция

```go
func tasksByStatus(tasks []Task, status string) []Task {
	arr := []Task{}
	for _, t := range tasks {
		if t.Status == status {
			arr = append(arr, t)
		}
	}
	return arr
}
```

### Вызов функции в main

```go
fmt.Print(tasksByStatus(tasks, "done"))
```

## Итог

В ходе практической работы я познакомилась со структурами, методами и указателями в языке Go. Научилась создавать методы для изменения данных, находить задачи по идентификатору и отбирать их по статусу. Также проверила работу программы на нескольких задачах с разными приоритетами и состояниями.
