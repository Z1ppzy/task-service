# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файлы из `migrations/` монтируются в `docker-entrypoint-initdb.d` и применяются только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Модель периодических задач

В сервисе различаются 3 состояния задачи:

- обычная задача: у записи нет `recurrence` и нет `sourceTaskId`;
- шаблон периодической задачи: у записи есть `recurrence`, но нет `sourceTaskId`;
- сгенерированный экземпляр: у записи есть `sourceTaskId` и `dueDate`, а `recurrence` уже отсутствует.

Правило периодичности хранится отдельно в таблице `task_recurrence_rules`, а конкретные экземпляры задач материализуются в таблице `tasks`.

## Принятые допущения

- Опорная дата правила обязательна и хранится как `startDate`.
- Для `daily` поддерживается только `intervalDays >= 1`.
- Для `monthly` допускаются только дни `1..30`. Значение `31` запрещено.
- Для `specific_dates` список не может быть пустым, не может содержать дублей и дат раньше `startDate`.
- Для `odd_even` нельзя одновременно передавать `intervalDays`, `dayOfMonth` или `specificDates`.
- Периодическая задача считается шаблоном, поэтому `dueDate` для неё должен быть пустым.
- Экземпляры задач создаются не фоновым worker'ом, а при чтении списка задач через `GET /api/v1/tasks`.
- Горизонт материализации ограничен 30 днями вперёд от текущей даты.
- Если `startDate` в прошлом, старые экземпляры не достраиваются задним числом: создаются только ближайшие будущие экземпляры в окне материализации.
- Повторный запуск генерации безопасен: в БД есть уникальный индекс на `(source_task_id, due_date)`.

## Поддерживаемые типы recurrence

### `daily`

```json
{
  "type": "daily",
  "startDate": "2026-04-07",
  "intervalDays": 2,
  "enabled": true
}
```

### `monthly`

```json
{
  "type": "monthly",
  "startDate": "2026-04-07",
  "dayOfMonth": 15,
  "enabled": true
}
```

### `specific_dates`

```json
{
  "type": "specific_dates",
  "startDate": "2026-04-07",
  "specificDates": ["2026-04-10", "2026-04-15"],
  "enabled": true
}
```

### `odd_even`

```json
{
  "type": "odd_even",
  "startDate": "2026-04-07",
  "oddEvenMode": "odd",
  "enabled": true
}
```

## Примеры запросов

### Создать обычную задачу

```json
{
  "title": "Подготовить релиз",
  "description": "Проверить changelog и миграции",
  "status": "new",
  "dueDate": "2026-04-10"
}
```

### Создать шаблон периодической задачи

```json
{
  "title": "Утренний обход",
  "description": "Проверить список пациентов",
  "status": "new",
  "recurrence": {
    "type": "daily",
    "startDate": "2026-04-07",
    "intervalDays": 2,
    "enabled": true
  }
}
```

### Отключить периодичность у существующей задачи

```json
{
  "title": "Утренний обход",
  "description": "Проверить список пациентов",
  "status": "new",
  "recurrence": null
}
```

## Что возвращает API

- `GET /api/v1/tasks/{id}` возвращает задачу и `recurrence`, если это шаблон.
- `GET /api/v1/tasks` перед выдачей списка достраивает экземпляры периодических задач на 30 дней вперёд и возвращает и шаблоны, и сгенерированные экземпляры.
- Для сгенерированных экземпляров в ответе заполняются `dueDate` и `sourceTaskId`.

## Тесты

Добавлены unit-тесты для доменной логики `Validate()` и `OccursOn()` в `internal/domain/task/recurrence_test.go`.

## Ограничения решения

- Генерация запускается только при чтении списка, без cron и фонового worker.
- Обновление шаблона удаляет будущие сгенерированные экземпляры и при следующем чтении создаёт их заново на актуальных данных шаблона.
- В текущем окружении Go toolchain не был доступен из shell, поэтому автоматический прогон `go test ./...` и форматирование `gofmt` нужно выполнить локально или в контейнере после запуска проекта.
