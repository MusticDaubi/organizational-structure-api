# Organizational Structure API

API для управления организационной структурой компании: подразделения и сотрудники.

---


## Возможности

### Подразделения
-  Создание корневых и дочерних подразделений
-  Построение дерева с настраиваемой глубиной (`depth=1..5`)
-  Обновление имени и родительского подразделения
-  Удаление в двух режимах:
    - `cascade` — каскадное удаление с детьми и сотрудниками
    - `reassign` — перевод сотрудников в другой отдел перед удалением
-  Валидация уникальности имени в рамках одного родителя
-  Защита от циклических ссылок в дереве

### Сотрудники
-  Создание сотрудника в подразделении
-  Валидация формата даты найма (`YYYY-MM-DD`)
-  Автоматический перевод при удалении подразделения (`reassign`)
-  Включение сотрудников в ответ при запросе дерева подразделения

### Инфраструктура
-  Чистая слоистая архитектура (`config → repository → service → handler`)
-  Контейнеризация через Docker + docker-compose
-  Миграции БД через [goose](https://github.com/pressly/goose)
-  Структурированное логирование через `slog` с `request_id`
-  Graceful shutdown с таймаутами
-  Интерактивная API-документация через Swagger UI

---

## Технологический стек

| Компонент | Технология                            |
|-----------|---------------------------------------|
| Язык | Go 1.25                               |
| Веб-фреймворк | `net/http` (стандартная библиотека)   |
| База данных | PostgreSQL 15+                        |
| ORM | GORM v2                               |
| Миграции | goose                                 |
| Логирование | `log/slog` (JSON/text)                |
| Тестирование | `testing`, `testify/mock`, `httptest` |
| Документация API | Swagger/OpenAPI 2.0 + swaggo          |
| Контейнеризация | Docker, docker-compose                |

---

## Архитектура

```text
├── cmd/
│   └── api/
│       └── main.go          # Точка входа: инициализация и запуск сервера
├── internal/
│   ├── config/              # Конфигурация из переменных окружения
│   ├── handler/             # HTTP-хендлеры (Controller layer)
│   ├── repository/          # Взаимодействие с БД (Data access layer)
│   ├── service/             # Бизнес-логика (Service layer)
│   └── logger/              # Настройка структурированного логгера
├── migrations/              # SQL-файлы миграций (goose)
├── docs/                    # Сгенерированная документация Swagger
├── Dockerfile               # Инструкции для сборки образа
├── docker-compose.yaml      # Описание окружения (App + DB)
└── go.mod                   # Зависимости проекта
```

## Требования

- **Go** 1.22 или выше
- **Docker** 20.10+ и **Docker Compose** 2.0+ (для контейнеризованного запуска)
- **PostgreSQL** 15+ (если запускаете локально без Docker)
- **goose** (опционально, для управления миграциями):
  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
- **swag** (опционально, для генерации Swagger):
  ```bash
  go install github.com/swaggo/swag/cmd/swag@latest
  
## Запуск через Docker

### 1. Клонируйте репозиторий
    git clone <your-repo-url>
    cd organizational-structure-api
### 2. Создайте файл конфигурации
    cp .env.example .env
#### В конфиг .env продублировать данные из env.example

### 3. Примените миграции 
    export PATH=$PATH:$(go env GOPATH)/bin
    goose -dir migrations postgres "host=localhost port=5432 user=postgres password=postgres dbname=org_structure sslmode=disable" up

### 4. Запустите сервисы
    docker compose up -d db app

### 5. Проверьте работоспособность
    curl -s http://localhost:8080/departments/1 | jq

### 6. Откройте Swagger UI
    http://localhost:8080/swagger/index.html

## API Rederence

### Базовый путь
    http://localhost:8080
### Endpoints

**POST /departments/** — Создать подразделение  
**GET /departments/{id}** — Получить подразделение с деревом  
**PATCH /departments/{id}** — Обновить подразделение  
**DELETE /departments/{id}** — Удалить подразделение  
**POST /departments/{id}/employees/** — Создать сотрудника

## Swagger документация

Интерактивная API-документация доступна по адресу:  
    http://localhost:8080/swagger/index.html

## Тестирование

### Запустить все тесты
  ```bash
  go test ./... -v