# Практическая работа №7. PostgreSQL из Go с помощью GORM

## Содержание

- [Код repository.go](#код-repositorygo)
- [Инструкция запуска](#инструкция-запуска)
- [Доступные команды](#доступные-команды)
- [Пример работы всех команд](#пример-работы-всех-команд)
- [Запуск тестов](#запуск-тестов)
- [Итог](#итог)

## Код repository.go

В файле `repository.go` реализованы функции для взаимодействия с базой данных PostgreSQL с помощью библиотеки GORM.

С их помощью можно получать список проектов и задач, находить отдельные задачи, создавать новые записи, изменять их статус и удалять задачи.

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Возвращаем список всех проектов, отсортированных по ID
func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project
	err := db.WithContext(ctx).
		Order("id ASC").
		Find(&projects).Error
	if err != nil {
		return nil, fmt.Errorf("Получение проектов: %w", err)
	}
	return projects, nil
}

// Возвращаем все задачи с предварительной загрузкой Project
func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("Получение задач: %w", err)
	}
	return tasks, nil
}

// Возвращаем задачи конкретного проекта с предзагрузкой и сортировкой
func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).
		Preload("Project").
		Where("Project_id = ?", id).
		Order("priority DESC, id ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("Получение задач проекта %d: %w", id, err)
	}
	return tasks, nil
}

// Ищем задачу по id, отдельно рассматриваем отсутствие записи
func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task
	err := db.WithContext(ctx).
		Preload("Project").
		Where("id = ?", id).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("Задача %d не найдена: %w", id, err)
		}
		return Task{}, fmt.Errorf("Поиск задачи %d: %w", id, err)
	}
	return task, nil
}

// Проверяем данные, существование проекта, создаем задачу и возвращаем ее с проектом
func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	CleanTitle, err := validateNewTask(title, priority)
	if err != nil {
		return Task{}, err
	}
	var project Project
	if err := db.WithContext(ctx).First(&project, projectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("Проект %d не найден: %w", projectID, err)
		}
		return Task{}, fmt.Errorf("Проверка проекта %d: %w", projectID, err)
	}

	task := Task{
		ProjectID: project.ID,
		Title:     CleanTitle,
		Status:    "new",
		Priority:  priority,
	}
	if err := db.WithContext(ctx).Create(&task).Error; err != nil {
		return Task{}, fmt.Errorf("Создание задачи: %w", err)
	}
	task.Project = project
	return task, nil
}

// Переводим задачу в статус done и проверяем существование строки
func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	res := db.WithContext(ctx).
		Model(&Task{}).
		Where("id = ?", id).
		Update("status", "done")
	if res.Error != nil {
		return fmt.Errorf("Обновление задачи %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("Задача %d не найдена: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}

// Удаляем задачу по ID и проверяем, что мы и правда что-то удалили
func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	res := db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Task{})
	if res.Error != nil {
		return fmt.Errorf("Удаление задачи %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("Задача %d не найдена: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
```

## Инструкция запуска

Для работы программы необходимо, чтобы PostgreSQL был запущен, а база данных `tasks_lab` содержала таблицы `projects` и `tasks`, созданные в предыдущей практической работе.

Перед запуском программы нужно задать строку подключения через переменную окружения `TASKS_DSN`. В ней указываются параметры доступа к базе данных.

```powershell
$env:TASKS_DSN = "host=localhost port=5432 user=postgres password=ТВОЙ_ПАРОЛЬ dbname=tasks_lab sslmode=disable"
```

Вместо `ТВОЙ_ПАРОЛЬ` необходимо указать пароль пользователя PostgreSQL.

Команды программы запускаются из корневой папки `Go_practices`. Файлы для запуска находятся в каталоге `cmd/task-db`.

## Доступные команды

Для взаимодействия с программой предусмотрены следующие команды.

**Просмотр всех проектов:**

```powershell
go run ./cmd/task-db projects
```

**Просмотр всех задач:**

```powershell
go run ./cmd/task-db list
```

**Получение задачи по ID:**

```powershell
go run ./cmd/task-db get 1
```

**Просмотр задач определённого проекта с сортировкой по убыванию приоритета:**

```powershell
go run ./cmd/task-db by-project 1
```

**Создание новой задачи:**

```powershell
go run ./cmd/task-db create 1 "Проверить работу GORM" 2
```

**Изменение статуса задачи на выполненный:**

```powershell
go run ./cmd/task-db complete 7
```

**Удаление задачи по ID:**

```powershell
go run ./cmd/task-db delete 7
```

## Пример работы всех команд

Ниже представлены результаты выполнения команд программы на базе данных `tasks_lab`.

**Просмотр проектов:**

```powershell
go run ./cmd/task-db projects

1 | Учебный бэкенд
2 | Мобильный клиент
```

**Просмотр всех задач:**

```powershell
go run ./cmd/task-db list

1 | проект 1 (Учебный бэкенд) | Временная задача | статус=new | приоритет=1
2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3
3 | проект 1 (Учебный бэкенд) | Изучить Go | статус=new | приоритет=2
4 | проект 2 (Мобильный клиент) | Настроить Flutter | статус=done | приоритет=2
```

**Получение задачи по ID:**

```powershell
go run ./cmd/task-db get 1

1 | проект 1 (Учебный бэкенд) | Временная задача | статус=new | приоритет=1
```

**Создание новой задачи:**

```powershell
go run ./cmd/task-db create 1 "Проверить работу GORM" 2

7 | проект 1 (Учебный бэкенд) | Проверить работу GORM | статус=new | приоритет=2
```

**Изменение статуса задачи:**

```powershell
go run ./cmd/task-db complete 7

задача 7 завершена
```

**Просмотр задач проекта:**

```powershell
go run ./cmd/task-db by-project 1

2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3
3 | проект 1 (Учебный бэкенд) | Изучить Go | статус=new | приоритет=2
7 | проект 1 (Учебный бэкенд) | Проверить работу GORM | статус=done | приоритет=2
1 | проект 1 (Учебный бэкенд) | Временная задача | статус=new | приоритет=1
```

**Удаление задачи:**

```powershell
go run ./cmd/task-db delete 7

задача 7 удалена
```

При повторном удалении той же задачи программа сообщает, что запись не найдена:

```powershell
go run ./cmd/task-db delete 7

ошибка: Задача 7 не найдена: record not found
exit status 1
```

### Пример ошибочного ввода

При попытке создать задачу с недопустимым приоритетом программа выводит сообщение об ошибке:

```powershell
go run ./cmd/task-db create 1 "Неправильный приоритет" 10

ошибка: название должно быть непустым, приоритет от 1 до 3
exit status 1
```

Также проверена обработка пустого названия. При передаче строки, состоящей только из пробела, программа отклоняет создание задачи:

```powershell
go run ./cmd/task-db create 1 ' ' 2

ошибка: название должно быть непустым, приоритет от 1 до 3
exit status 1
```

Дополнительно проверена обработка несуществующих записей. При обращении к задаче с ID `999` программа сообщает, что задача не найдена. При попытке создать задачу для несуществующего проекта с ID `999` выводится соответствующая ошибка.

## Запуск тестов

Для проверки работы программы используются автоматические тесты. Они запускаются из корневой папки проекта командой:

```powershell
go test ./cmd/task-db
```

**Результат:**

```text
ok example.com/go-practice-01/cmd/task-db 1.172s
```

Дополнительно была выполнена проверка статического анализа:

```powershell
go vet ./cmd/task-db
```

Команда завершилась без ошибок.

Также была проведена общая проверка всех практических работ:

```powershell
go test ./...
```

Все тесты завершились успешно.

## Итог

В ходе практической работы я научилась подключать Go-приложение к PostgreSQL с помощью GORM. Я реализовала просмотр, создание, изменение и удаление задач, проверила работу команд и обработку ошибок, а также успешно запустила автоматические тесты.
