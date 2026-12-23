# Практическая работа №4. Интерфейсы, ошибки и консольное приложение

## Содержание

- [Код программы](#код-программы-для-задания-из-практической-работы-4)
- [Запуск программы](#запуск-и-вывод-в-терминале)
- [Таблица с проверками](#таблица-проверок)
- [Итог](#итог)

## Код программы для задания из практической работы №4

```go
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	ErrNotFound = errors.New("задача не найдена")
	ErrInvalid  = errors.New("неверные данные задачи")
)

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority int
}

type TaskStore interface {
	Add(title string, priority int) (Task, error)
	Get(id int) (Task, error)
	Complete(id int) error
	Delete(id int) error
	List() []Task
}

type MemoryStore struct {
	tasks  []Task
	nextID int
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{nextID: 1} }

func (s *MemoryStore) Add(title string, priority int) (Task, error) {
	// TODO: проверьте строку и приоритет, добавьте Task, увеличьте nextID.
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, fmt.Errorf("Название пустое: %w", ErrInvalid)
	}
	if priority < 1 || priority > 3 {
		return Task{}, fmt.Errorf("Приоритет %d вне диапазона 1–3: %w", priority, ErrInvalid)
	}
	task := Task{
		ID:       s.nextID,
		Title:    title,
		Status:   "new",
		Priority: priority,
	}
	s.tasks = append(s.tasks, task)
	s.nextID++

	return task, nil
}

func (s *MemoryStore) Get(id int) (Task, error) {
	// TODO: найдите задачу или верните ошибку через %w.
	for _, task := range s.tasks {
		if task.ID == id {
			return task, nil
		}
	}
	return Task{}, fmt.Errorf("id %d: %w", id, ErrNotFound)
}

func (s *MemoryStore) Complete(id int) error {
	// TODO: изменяйте s.tasks[i], а не копию.
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Status = "done"
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) Delete(id int) error {
	// TODO: удалите задачу по индексу.
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) List() []Task {
	// TODO: верните копию среза.
	return append([]Task(nil), s.tasks...)
}

func readLine(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

func report(err error) {
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Такой задачи нет")
	} else if errors.Is(err, ErrInvalid) {
		fmt.Println("Неверные данные:", err)
	} else if err != nil {
		fmt.Println("Ошибка:", err)
	}
}

func run(store TaskStore, scanner *bufio.Scanner) {
	defer fmt.Println("Работа приложения завершена")
	for {
		fmt.Println("\n1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход")
		cmd, ok := readLine(scanner, "> ")
		if !ok || cmd == "0" {
			return
		}
		switch cmd {
		case "1":
			title, ok := readLine(scanner, "Название: ")
			if !ok {
				return
			}
			raw, ok := readLine(scanner, "Приоритет (1–3): ")
			if !ok {
				return
			}
			priority, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Println("Введите число")
				continue
			}
			task, err := store.Add(title, priority)
			if err != nil {
				report(err)
				continue
			}
			fmt.Printf("Создана задача #%d\n", task.ID)
		case "2":
			for _, task := range store.List() {
				fmt.Printf("#%d %s [%s], приоритет %d\n", task.ID, task.Title, task.Status, task.Priority)
			}
		case "3", "4":
			raw, ok := readLine(scanner, "ID: ")
			if !ok {
				return
			}
			id, err := strconv.Atoi(raw)
			if err != nil {
				fmt.Println("Введите число")
				continue
			}
			if cmd == "3" {
				err = store.Complete(id)
			} else {
				err = store.Delete(id)
			}
			report(err)
			if err == nil {
				fmt.Println("Готово")
			}
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func main() {
	run(NewMemoryStore(), bufio.NewScanner(os.Stdin))
}
```

## Запуск и вывод в терминале

```text
go run ./Project_4/task-cli/main.go

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход
> 1
Название: Проверить код
Приоритет (1–3): 1
Создана задача #1

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход
> 2
#1 Проверить код [new], приоритет 1

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход
> 3
ID: 1
Готово

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход
> 2
#1 Проверить код [done], приоритет 1

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход
> 4
ID: 1
Готово

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход
> 2

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход
> 0
Работа приложения завершена
```

## Таблица проверок

| Действие | Фактический вывод |
| --- | --- |
| Показать список сразу после запуска | Список пустой, дополнительных сообщений нет |
| Добавить `Изучить Go`, приоритет 2 | `Создана задача #1` |
| Посмотреть список после добавления | `#1 Изучить Go [new], приоритет 2` |
| Добавить название из одних пробелов | `Неверные данные: Название пустое: неверные данные задачи` |
| Добавить задачу с приоритетом 0 | `Неверные данные: Приоритет 0 вне диапазона 1–3: неверные данные задачи` |
| Добавить задачу с приоритетом 4 | `Неверные данные: Приоритет 4 вне диапазона 1–3: неверные данные задачи` |
| Добавить `Написать API`, приоритет 3 | `Создана задача #2` |
| Завершить задачу с ID=1 | `Готово`, статус задачи меняется на `done` |
| Завершить задачу с ID=1 повторно | `Готово`, ошибки нет |
| Завершить задачу с ID=99 | `Такой задачи нет` |
| Удалить задачу с ID=1 | `Готово`, задача удаляется |
| Удалить задачу с ID=1 повторно | `Такой задачи нет` |
| Добавить новую задачу после удаления | Создаётся задача с ID=3, поскольку номера не повторяются |
| Ввести неизвестную команду | `Неизвестная команда` |
| Ввести буквы вместо приоритета или ID | `Введите число` |
| Ввести команду 0 | `Работа приложения завершена` |

## Итог

В ходе практической работы было разработано консольное приложение для управления списком задач на языке Go. Были применены интерфейсы, структуры, методы и механизмы обработки ошибок. Реализованы добавление, просмотр, завершение и удаление задач, а также проверка введённых данных и обработка некорректных команд. Проведённые проверки подтвердили корректную работу основных функций приложения, сохранение уникальных идентификаторов задач и обработку различных ошибок.
