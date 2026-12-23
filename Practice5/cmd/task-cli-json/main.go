package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"example.com/go-practice-01/internal/persistence"
	"example.com/go-practice-01/internal/tasks"
)

func main() {
	path := os.Getenv("TASKS_FILE")
	if path == "" {
		path = "tasks.json"
	}

	state, err := persistence.Load(path)
	if err != nil {
		fmt.Println("Ошибка загрузки:", err)
		return
	}

	store := tasks.NewMemoryStore()
	if err := store.Restore(state); err != nil {
		fmt.Println("Ошибка восстановления:", err)
		return
	}

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Менеджер задач с JSON")
	fmt.Println("Команды: add, list, complete, delete, exit")

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		command, args, _ := strings.Cut(line, " ")

		switch command {
		case "add":
			parts := strings.SplitN(strings.TrimSpace(args), " ", 2)
			if len(parts) != 2 {
				fmt.Println("Использование: add <приоритет> <название>")
				continue
			}

			priority, err := strconv.Atoi(parts[0])
			if err != nil {
				fmt.Println("Приоритет должен быть числом")
				continue
			}

			task, err := store.Add(parts[1], priority)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}

			if err := persistence.Save(path, store.Snapshot()); err != nil {
				fmt.Println("Ошибка сохранения:", err)
				continue
			}

			fmt.Printf("Добавлена задача: %+v\n", task)

		case "list":
			list := store.List()

			if len(list) == 0 {
				fmt.Println("Список задач пуст")
				continue
			}

			for _, task := range list {
				fmt.Printf(
					"ID: %d | %s | Статус: %s | Приоритет: %d\n",
					task.ID,
					task.Title,
					task.Status,
					task.Priority,
				)
			}

		case "complete":
			id, err := strconv.Atoi(strings.TrimSpace(args))
			if err != nil {
				fmt.Println("Использование: complete <id>")
				continue
			}

			if err := store.Complete(id); err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}

			if err := persistence.Save(path, store.Snapshot()); err != nil {
				fmt.Println("Ошибка сохранения:", err)
				continue
			}

			fmt.Println("Задача выполнена")

		case "delete":
			id, err := strconv.Atoi(strings.TrimSpace(args))
			if err != nil {
				fmt.Println("Использование: delete <id>")
				continue
			}

			if err := store.Delete(id); err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}

			if err := persistence.Save(path, store.Snapshot()); err != nil {
				fmt.Println("Ошибка сохранения:", err)
				continue
			}

			fmt.Println("Задача удалена")

		case "exit":
			fmt.Println("Программа завершена")
			return

		default:
			fmt.Println("Неизвестная команда")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка ввода:", err)
	}
}