# Практики 1–2. Знакомство с Go

Курс «Бэкенд-разработка на языке Go».

## Содержание
- [Практика 1](#практика-1)
  - [Запуск первой программы](#запуск-первой-программы)
  - [Задание "Карточка участника курса"](#код-и-запуск-программы-для-задания-карточка-участника-курса)
  - [Задание "Перевод минут в часы"](#код-и-запуск-программы-для-задания-перевод-минут-в-часы)
  - [Дополнительные задания](#дополнительные-программы)
- [Практика 2](#практика-2)
  - [Задание "task summary"](#код-и-запуск-программы-для-задания-в-практической-работе-2-оно-тут-единственное)
- [Итог](#итог)

## Окружение

- Операционная система: Windows.
- Версия Go: go1.27.3 windows/amd64.
- Редактор: Visual Studio Code.

## Выполнено

- Проверила, что проект запускается локально.
- Создала репозиторий на GitHub и подключила к нему go-practice-01.
- Изучила теорию к первой практике и выполнила задания.
- Выполнила практику 1.

---

- Изучила материал о циклах и условиях во второй практике.
- Разобралась с массивами и map.
- Написала и отредактировала код задания.
- Выполнила практику 2.

# Практика 1

## Запуск первой программы

Проверила запуск первой программы и посмотрела результат её выполнения в терминале.

```text
go run .
Привет! Это моя первая программа на Go. А еще это измененный текст
```

## Задание «Карточка участника курса»

### Код

```go
package main

import "fmt"

func main() {
	const course = "Бэкенд-разработка на языке Go"
	name := "Юлиана"
	var group string = "Учебная-01"
	completed := 6
	var ready bool = true

	fmt.Printf("Участник: %s\n", name)
	fmt.Printf("Группа: %s\n", group)
	fmt.Println("Курс:", course)
	fmt.Printf("Завершено работ: %d\n", completed)
	fmt.Printf("Интерес к бэкенду: %t\n", ready)
}
```

### Запуск в терминале

```text
go run ./cmd/card
Участник: Юлиана
Группа: Учебная-01
Курс: Бэкенд-разработка на языке Go
Завершено работ: 6
Интерес к бэкенду: true
```

## Задание «Перевод минут в часы»

### Код

```go
package main

import "fmt"

func main() {
	var totalMinutes int
	fmt.Print("Введите количество минут: ")

	// Этот блок ввода дан готовым; вычисления добавьте самостоятельно.
	_, err := fmt.Scan(&totalMinutes)
	if err != nil {
		fmt.Println("Ошибка: нужно ввести целое число.")
		return
	}
	if totalMinutes < 0 {
		fmt.Println("Ошибка: количество минут не должно быть отрицательным.")
		return
	}

	const cnt_min = 60
	var hours int = totalMinutes / cnt_min
	var minutes int = totalMinutes % cnt_min

	// TODO: объявите константу — количество минут в одном часе.
	// TODO: вычислите полные часы и оставшиеся минуты.
	// TODO: выведите результаты в формате задания 3.
	fmt.Printf("Получено минут: %d.\nВычисления:\n", totalMinutes)
	fmt.Printf("%d / 60 = %d\n%d - %d * 60 = %d\n", totalMinutes, hours, totalMinutes, hours, minutes)
	fmt.Printf("Полных часов: %d\n", hours)
	fmt.Printf("Оставшихся минут: %d\n", minutes)
}
```

### Запуск в терминале

```text
go run ./cmd/time-converter
Введите количество минут: 125
Получено минут: 125.
Вычисления:
125 / 60 = 2
125 - 2 * 60 = 5
Полных часов: 2
Оставшихся минут: 5
```

### Проверка различных наборов

| Ввод | Полных часов | Оставшихся минут | Наличие ошибок |
| --- | --- | --- | --- |
| 0 | 0 | 0 | Ошибок нет |
| 59 | 0 | 59 | Ошибок нет |
| 60 | 1 | 0 | Ошибок нет |
| 125 | 2 | 5 | Ошибок нет |
| 1500 | 25 | 0 | Ошибок нет |
| -1 | - | - | Ошибка: число не должно быть отрицательным |
| abc | - | - | Ошибка: нужно ввести целое число |

## Дополнительное задание

### Задание «Среднее время решения»

### Код

```go
package main

import "fmt"

func main() {
	var n1 int = 20
	var n2 int = 25
	var n3 int = 35

	var summa int = n1 + n2 + n3
	fmt.Println("Сумма:", summa)
	var fsumma float64 = float64(summa)
	var nums float64 = 3.0
	var avg float64 = fsumma / nums
	fmt.Printf("Среднее арифметическое: %.2f\n", avg)
}
```

### Запуск в терминале

```text
go run ./cmd/average
Сумма: 80
Среднее арифметическое: 26.67
```

# Практика 2

## Задание по работе со статусами задач

### Код

```go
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
```

### Запуск в терминале

```text
go run ./cmd/task-summary
Задач всего: 5
1. Новая
2. В работе
3. Завершена
4. Завершена
5. Новая
Завершено: 2
Статистика: new=2, in_progress=1, done=2
Индекс первой указанной задачи (done): 2
Процент выполненных задач: 40.000000
```

## Итог

Все обязательные задания выполнены.
