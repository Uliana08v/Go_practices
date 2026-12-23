# Практическая работа №7. PostgreSQL из Go с помощью GORM

## Содержание

- [Код repository.go](#код-repositorygo)
- [Инструкция запуска](#инструкция-запуска)
- [Доступные команды](#доступные-команды)
- [Пример работы всех команд](#пример-работы-всех-команд)
- [Запуск тестов](#запуск-тестов)
- [Итог](#итог)

## Код repository.go

В данном файле реализованы функции для взаимодействия с базой данных PostgreSQL с использованием библиотеки GORM.

С помощью этих функций можно получать список проектов и задач, находить отдельные задачи, создавать новые записи, изменять их статус и удалять задачи.

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Возвращаем список всех проектов, отсортированного по ID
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

Перед запуском программы необходимо убедиться, что контейнер PostgreSQL со схемой таблиц `projects` и `tasks` запущен.

Затем нужно задать строку подключения через переменную окружения `TASKS_DSN`, указав собственные параметры доступа к базе данных.

```powershell
$env:TASKS_DSN = 'host=127.0.0.1 port=55432 user=<DB_USER> password=<DB_PASSWORD> dbname=<DB_NAME> sslmode=disable'
```

## Доступные команды

Для взаимодействия с программой предусмотрены следующие команды.

**Просмотр всех проектов:**

```powershell
go run ./Project_7/task-db projects
```

**Просмотр всех задач:**

```powershell
go run ./Project_7/task-db list
```

**Получение задачи по ID:**

```powershell
go run ./Project_7/task-db get 1
```

**Просмотр задач определённого проекта с сортировкой по убыванию приоритета:**

```powershell
go run ./Project_7/task-db by-project 1
```

**Создание новой задачи:**

```powershell
go run ./Project_7/task-db create 1 "Написать документацию" 2
```

**Изменение статуса задачи на выполненный:**

```powershell
go run ./Project_7/task-db complete 1
```

**Удаление задачи по ID:**

```powershell
go run ./Project_7/task-db delete 1
```

## Пример работы всех команд

Ниже представлены результаты выполнения основных команд программы.

```powershell
go run ./Project_7/task-db projects       
1 | Учебный бэкенд
2 | Мобильный клиент
3 | Аналитика

go run ./Project_7/task-db list    
1 | проект 1 (Учебный бэкенд) | Временная задача | статус=done | приоритет=1
2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3
3 | проект 1 (Учебный бэкенд) | Изучить Go | статус=new | приоритет=2
4 | проект 2 (Мобильный клиент) | Настроить Flutter | статус=done | приоритет=2
6 | проект 1 (Учебный бэкенд) | Разобраться с GORM | статус=done | приоритет=2

go run ./Project_7/task-db get 2
2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3

go run ./Project_7/task-db create 1 "Демонстрация для README" 2 
9 | проект 1 (Учебный бэкенд) | Демонстрация для README | статус=new | приоритет=2

go run ./Project_7/task-db complete 9                          
задача 9 завершена

go run ./Project_7/task-db by-project 1
2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3
3 | проект 1 (Учебный бэкенд) | Изучить Go | статус=new | приоритет=2
6 | проект 1 (Учебный бэкенд) | Разобраться с GORM | статус=done | приоритет=2
9 | проект 1 (Учебный бэкенд) | Демонстрация для README | статус=done | приоритет=2
1 | проект 1 (Учебный бэкенд) | Временная задача | статус=done | приоритет=1

go run ./Project_7/task-db delete 9    
задача 9 удалена

go run ./Project_7/task-db delete 9
ошибка: Задача 9 не найдена: record not found
exit status 1
```

### Пример ошибочного ввода

При попытке создать задачу с некорректным приоритетом программа выводит сообщение об ошибке.

```powershell
go run ./Project_7/task-db create 1 "Тест ошибки" 999999
ошибка: приоритет должен быть целым числом 1..3: strconv.ParseInt: parsing "999999": value out of range
exit status 1
```

## Запуск тестов

Для проверки работы программы необходимо задать переменную окружения `TASKS_TEST_DSN` и выполнить команду запуска тестов.

```powershell
$env:TASKS_TEST_DSN = 'host=127.0.0.1 port=55432 user=<DB_USER> password=<DB_PASSWORD> dbname=<DB_NAME> sslmode=disable'
go test -v ./Project_7/task-db
```

**Результат:** все тесты пройдены успешно.

## Итог

В ходе практической работы я научилась взаимодействовать с PostgreSQL из Go с помощью GORM. Я реализовала основные операции с проектами и задачами, а также проверила работу программы и её обработку ошибок.
