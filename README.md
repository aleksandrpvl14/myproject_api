

Простой REST API для управления задачами (Todo List), реализованный на чистом Go без внешних фреймворков (только стандартная библиотека).

Цель проекта — продемонстрировать:
- чистую архитектуру (разделение на слои: domain, storage, service, handlers)
- использование интерфейсов для хранилища (in-memory + легко подключается PostgreSQL)
- thread-safe работу с данными
- graceful shutdown
- базовое логирование запросов

Технологии

- Go 1.21+ (только stdlib: net/http, encoding/json, sync, context и т.д.)
- In-memory хранилище (map + RWMutex)
- Возможность легко заменить на PostgreSQL (интерфейс TaskStorage)

Структура проекта
myproject_api/
├── cmd/api/              → точка входа (main.go)
├── internal/
│   ├── domain/           → бизнес-модели (Task, TaskStatus)
│   ├── handlers/         → HTTP-обработчики и ответы
│   ├── service/          → бизнес-логика
│   ├── storage/          → интерфейс + реализация in-memory
│   └── middleware/       → логирование запросов
├── go.mod
├── go.sum
├── README.md                 ← основной файл документации
└── .gitignore                ← обязательно!


Запуск:

Требования

- Go 1.21 или новее

Шаги

1. Склонируйте репозиторий

bash
git clone https://github.com/aleksandrpvl14/myproject_api.git
cd myproject_api
2. Запустите сервер

go run cmd/api/main.go


API Endpoints
Базовый путь: /api


Примеры curl
// create
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Купить молоко", "description": "Только 3.2%"}'

// task all
curl http://localhost:8080/api/tasks

// task complete
curl "http://localhost:8080/api/tasks?status=completed"

// task
curl http://localhost:8080/api/tasks/20260309123456-1234

// update task
curl -X PUT http://localhost:8080/api/tasks/20260309123456-1234 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'

// delete task
curl -X DELETE http://localhost:8080/api/tasks/20260309123456-1234
# myproject_api
# myproject_api
