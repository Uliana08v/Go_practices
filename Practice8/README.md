# Практическая работа №8. HTTP-сервер на стандартной библиотеке Go

## Содержание

- [Код handler.go](#код-handlergo)
- [Запуск сервера](#запуск-сервера)
- [Маршруты и коды ответов](#маршруты-и-коды-ответов)
- [Примеры запросов](#примеры-запросов)
- [Запуск тестов](#запуск-тестов)
- [Итог](#итог)

## Код handler.go

В файле `handler.go` реализована обработка HTTP-запросов с помощью стандартной библиотеки Go. Сервер поддерживает проверку состояния, получение списка задач и создание новых задач. Также предусмотрена проверка входящих данных и обработка возможных ошибок.

```go
package httpdemo

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

type createTaskRequest struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
}

func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(store.List())
	})
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "ожидается Content-Type: application/json", http.StatusUnsupportedMediaType)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		defer r.Body.Close()

		var input createTaskRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&input); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "тело запроса слишком большое", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "неккоректный JSON", http.StatusBadRequest)
			return
		}

		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "лишние данные после JSON-объекта", http.StatusBadRequest)
			return
		}

		task, err := store.Add(input.Title, input.Priority)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(task)
	})
	return mux
}
```

## Запуск сервера

Для запуска HTTP-сервера используется команда:

```powershell
go run ./Project_8/cmd/task-http
```

После запуска сервер становится доступен по адресу `http://localhost:8080`. Для ограничения времени ожидания заголовков запросов установлено значение `ReadHeaderTimeout: 5s`.

## Маршруты и коды ответов

В программе реализованы три основных HTTP-маршрута:

- **`GET /health`** — проверяет работоспособность сервера. При успешном запросе возвращается код `200 OK` и JSON-ответ `{"status":"ok"}`.
- **`GET /tasks`** — возвращает список всех задач в формате JSON. При отсутствии задач отправляется пустой список `[]`.
- **`POST /tasks`** — создаёт новую задачу и возвращает код `201 Created` вместе с данными созданной задачи.

При обработке запросов также предусмотрены следующие коды ошибок:

- `415 Unsupported Media Type` — возвращается, если заголовок `Content-Type` отсутствует или имеет неверное значение. Ожидается `application/json`.
- `413 Request Entity Too Large` — возникает, если размер тела запроса превышает 1 Мб. Для ограничения используется `http.MaxBytesReader`.
- `400 Bad Request` — возвращается при некорректном JSON, наличии неизвестных полей, нескольких JSON-объектов в запросе или нарушении правил создания задачи. Например, если название пустое или приоритет не входит в диапазон `1..3`.
- `404 Not Found` и `405 Method Not Allowed` — автоматически обрабатываются маршрутизатором `http.ServeMux` при обращении к неизвестному пути или использовании неподдерживаемого HTTP-метода.

## Примеры запросов

Для проверки работы сервера используются следующие команды:

```powershell
# Проверка состояния
curl.exe -i http://localhost:8080/health

# Создание задачи
Invoke-WebRequest -Uri http://localhost:8080/tasks -Method Post -ContentType "application/json; charset=utf-8" -Body '{"title":"Изучить HTTP","priority":2}'

# Получение списка задач
curl.exe -i http://localhost:8080/tasks
```

## Запуск тестов

Для проверки корректности работы программы выполняются следующие команды:

```powershell
go test -v ./Project_8/internal/httpdemo
go vet ./Project_8/...
```

### Вывод тестов

В результате запуска тестов были получены следующие результаты:

```powershell
go test -v ./Project_8/internal/httpdemo
=== RUN   TestHealth
--- PASS: TestHealth (0.00s)
=== RUN   TestCreateAndList
--- PASS: TestCreateAndList (0.00s)
=== RUN   TestErrors
=== RUN   TestErrors/no_header
=== RUN   TestErrors/wrong_header
=== RUN   TestErrors/bad_JSON
=== RUN   TestErrors/unknown_field
=== RUN   TestErrors/two_JSON
=== RUN   TestErrors/blank_title
=== RUN   TestErrors/bad_priority
=== RUN   TestErrors/no_priority
--- PASS: TestErrors (0.01s)
    --- PASS: TestErrors/no_header (0.00s)
    --- PASS: TestErrors/wrong_header (0.00s)
    --- PASS: TestErrors/bad_JSON (0.00s)
    --- PASS: TestErrors/unknown_field (0.00s)
    --- PASS: TestErrors/two_JSON (0.00s)
    --- PASS: TestErrors/blank_title (0.00s)
    --- PASS: TestErrors/bad_priority (0.00s)
    --- PASS: TestErrors/no_priority (0.00s)
=== RUN   TestRouting
--- PASS: TestRouting (0.00s)
=== RUN   TestConcurrentStore
--- PASS: TestConcurrentStore (0.00s)
PASS
ok      example.com/go-practice-01/Project_8/internal/httpdemo  0.976s
```

Все тесты завершились успешно. Проверена работа основных маршрутов, создание задач, обработка ошибок, маршрутизация и одновременная работа с хранилищем.

## Итог

В ходе практической работы я научилась создавать HTTP-сервер на стандартной библиотеке Go. Реализовала обработку запросов, создание и получение задач, а также проверку входящих данных. Работу сервера проверила с помощью тестов.
