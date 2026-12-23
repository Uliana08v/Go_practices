# Практика 3. Структуры, методы и указатели

## Содержание

- [Код программы для задания](https://github.com/EgoZaDV/go-practice/tree/main/Project_3#%D0%BA%D0%BE%D0%B4-%D0%BF%D1%80%D0%BE%D0%B3%D1%80%D0%B0%D0%BC%D0%BC%D1%8B-%D0%B4%D0%BB%D1%8F-%D0%B7%D0%B0%D0%B4%D0%B0%D0%BD%D0%B8%D1%8F-%D0%B8%D0%B7-%D0%BF%D1%80%D0%B0%D0%BA%D1%82%D0%B8%D1%87%D0%B5%D1%81%D0%BA%D0%BE%D0%B9-%D1%80%D0%B0%D0%B1%D0%BE%D1%82%D1%8B-3)
- [Результат выполнения программы](https://github.com/EgoZaDV/go-practice/tree/main/Project_3#%D0%B7%D0%B0%D0%BF%D1%83%D1%81%D0%BA-%D0%B8-%D0%B2%D1%8B%D0%B2%D0%BE%D0%B4-%D0%B2-%D1%82%D0%B5%D1%80%D0%BC%D0%B8%D0%BD%D0%B0%D0%BB%D0%B5)
- [Дополнительное задание](https://github.com/EgoZaDV/go-practice/tree/main/Project_3#%D0%B4%D0%BE%D0%BF%D0%BE%D0%BB%D0%BD%D0%B8%D1%82%D0%B5%D0%BB%D1%8C%D0%BD%D0%BE%D0%B5-%D0%B7%D0%B0%D0%B4%D0%B0%D0%BD%D0%B8%D0%B5)
- [Итог](https://github.com/EgoZaDV/go-practice/tree/main/Project_3#%D0%B8%D1%82%D0%BE%D0%B3)

## Код программы для задания из практики 3

```go
package main

import "fmt"

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority int
}

// Функция по выводу всех переменных у task (id, название, статус и приоритет)
func (t Task) Summary() string {
	return fmt.Sprintf("#%d %s [%s], приоритет %d", t.ID, t.Title, t.Status, t.Priority)
}

func (t *Task) Complete() {
	t.Status = "done"
}

func (t *Task) SetPriority(priority int) bool {
	if priority < 1 || priority > 3 {
		return false
	}
	t.Priority = priority
	return true
}

func findTaskByID(tasks []Task, id int) *Task {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

func tasksByStatus(tasks []Task, status string) []Task {
	var result []Task
	for i := range tasks {
		if tasks[i].Status == status {
			result = append(result, tasks[i])
		}
	}
	return result
}

func main() {
	tasks := []Task{
		{ID: 1, Title: "Установить Go", Status: "done", Priority: 1},
		{ID: 2, Title: "Освоить функции", Status: "in_progress", Priority: 2},
		{ID: 3, Title: "Изучить структуры", Status: "new", Priority: 3},
	}
	for i := range tasks {
		if tasks[i].ID == 2 {
			tasks[i].Complete()
			tasks[i].SetPriority(3)
		}
	}
	// Считаем завершенные задачи
	finished := 0
	for i := range tasks {
		if tasks[i].Status == "done" {
			finished++
		}
	}

	// Выводим все tasks с помощью функции summary
	for _, task := range tasks {
		fmt.Println(task.Summary())
	}

	fmt.Printf("Задач завершено: %d\n", finished)

	// ID 99 у tasks нет, выводится сообщение об ошибке
	if findTaskByID(tasks, 99) == nil {
		fmt.Printf("Задача с ID %d не найдена\n", 99)
	}

	// Проверка случая, когда совпадения есть
	newTasks := tasksByStatus(tasks, "new")
	fmt.Printf("Найдено задач со статусом 'new': %d\n", len(newTasks))

	// Случай, когда совпадений нет
	inprogressTasks := tasksByStatus(tasks, "in_progress")
	if len(inprogressTasks) == 0 {
		fmt.Println("Срез пустой")
	}
}
```

## Запуск и вывод в терминале

Для проверки работы программы запустила её через терминал. Полученный результат представлен ниже.

```text
go run ./Project_3/cmd/task-model
#1 Установить Go [done], приоритет 1
#2 Освоить функции [done], приоритет 3
#3 Изучить структуры [new], приоритет 3
Задач завершено: 2
Задача с ID 99 не найдена
Найдено задач со статусом 'new': 1
Срез пустой
```

## Дополнительное задание

Дополнительное задание уже включено в основную программу. Для него была реализована функция, которая позволяет находить задачи по указанному статусу.

### Функция

```go
func tasksByStatus(tasks []Task, status string) []Task {
	var result []Task
	for i := range tasks {
		if tasks[i].Status == status {
			result = append(result, tasks[i])
		}
	}
	return result
}
```

### Вызов функции в main

```go
// Проверка случая, когда совпадения есть
newTasks := tasksByStatus(tasks, "new")
fmt.Printf("Найдено задач со статусом 'new': %d\n", len(newTasks))

// Случай, когда совпадений нет
inprogressTasks := tasksByStatus(tasks, "in_progress")
if len(inprogressTasks) == 0 {
	fmt.Println("Срез пустой")
}
```

## Итог

В ходе практической работы я изучила структуры, методы и указатели в языке Go. Также реализовала поиск задач по идентификатору и статусу, проверила изменение состояния задач и их приоритетов. Все задания выполнены.
