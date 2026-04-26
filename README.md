# Task Service

HTTP API на Go для управления задачами врачей и медперсонала.

## Что реализовано

- CRUD задач:
  - `POST /api/v1/tasks`
  - `GET /api/v1/tasks`
  - `GET /api/v1/tasks/{id}`
  - `PUT /api/v1/tasks/{id}`
  - `DELETE /api/v1/tasks/{id}`
- Создание обычной задачи в старом формате без `recurrence`.
- Создание периодических задач как набора отдельных задач-экземпляров.
- Поля задачи:
  - `scheduled_date` в формате `YYYY-MM-DD` или `null`;
  - `recurrence_group_id` для связи экземпляров одной серии.
- Фильтры списка:
  - `date_from`;
  - `date_to`;
  - `recurrence_group_id`.
- Сохранение правила периодичности в таблице `recurrence_rules`.

## Поддерживаемая периодичность

- `daily` - каждый `interval_days` день между `start_date` и `end_date`.
- `monthly` - на конкретное число месяца `day_of_month` от 1 до 30. Если такой даты в месяце нет, месяц пропускается.
- `specific_dates` - только явно указанные даты.
- `month_parity` - четные или нечетные числа месяца между `start_date` и `end_date`.

Все даты принимаются строго в формате `YYYY-MM-DD`.

## Быстрый запуск

Требования:

- Go `1.23+`
- Docker и Docker Compose

Запуск через Docker Compose:

```bash
docker compose up --build
```

После запуска сервис доступен по адресу:

```text
http://localhost:8080
```

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## Пересоздание БД

Миграции монтируются в контейнер Postgres через `docker-entrypoint-initdb.d` и выполняются только при инициализации пустого volume.

Если локальный Postgres уже запускался со старой схемой, пересоздайте volume:

```bash
docker compose down -v
docker compose up --build
```

## Примеры запросов

Обычная задача:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Позвонить пациенту",
    "description": "Уточнить самочувствие",
    "status": "new",
    "scheduled_date": "2026-05-10"
  }'
```

Ежедневная задача каждые 2 дня:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Ежедневный обзвон пациентов",
    "description": "Проверить состояние пациентов после операции",
    "status": "new",
    "recurrence": {
      "type": "daily",
      "start_date": "2026-05-01",
      "end_date": "2026-05-10",
      "interval_days": 2
    }
  }'
```

Ежемесячная задача:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Сформировать отчет",
    "description": "Ежемесячная отчетность",
    "status": "new",
    "recurrence": {
      "type": "monthly",
      "start_date": "2026-01-01",
      "end_date": "2026-06-30",
      "day_of_month": 15
    }
  }'
```

Конкретные даты:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Инвентаризация",
    "description": "Проверить остатки",
    "status": "new",
    "recurrence": {
      "type": "specific_dates",
      "dates": ["2026-05-03", "2026-05-10", "2026-05-17"]
    }
  }'
```

Четные дни месяца:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Формирование отчетности по четным дням",
    "description": "Подготовить отчет",
    "status": "new",
    "recurrence": {
      "type": "month_parity",
      "start_date": "2026-05-01",
      "end_date": "2026-05-31",
      "parity": "even"
    }
  }'
```

Нечетные дни месяца:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Формирование отчетности по нечетным дням",
    "description": "Подготовить отчет",
    "status": "new",
    "recurrence": {
      "type": "month_parity",
      "start_date": "2026-05-01",
      "end_date": "2026-05-31",
      "parity": "odd"
    }
  }'
```

Фильтр по датам:

```bash
curl "http://localhost:8080/api/v1/tasks?date_from=2026-05-01&date_to=2026-05-31"
```

Фильтр по серии:

```bash
curl "http://localhost:8080/api/v1/tasks?recurrence_group_id=a905d8f432e542d6ac84f6fdd8ad21a9"
```

## Валидация

- `title` обязателен и не может быть пустым.
- `status` должен быть одним из `new`, `in_progress`, `done`.
- `start_date` должен быть меньше или равен `end_date`.
- За один запрос можно создать не больше 366 задач-экземпляров.
- Для `daily` обязателен `interval_days >= 1`.
- Для `monthly` обязателен `day_of_month` от 1 до 30.
- Для `specific_dates` список `dates` обязателен и не может быть пустым.
- Дубликаты в `specific_dates` аккуратно удаляются: создается одна задача на одну календарную дату, даты сортируются по возрастанию.
- Для `month_parity` поле `parity` может быть только `even` или `odd`.

## Принятые решения

- Периодическая задача создается как набор отдельных задач-экземпляров. В медицинском task tracker врачу удобнее видеть конкретную задачу на конкретный календарный день.
- Все экземпляры одной серии связываются через `recurrence_group_id`.
- Правило серии сохраняется отдельно в `recurrence_rules`, чтобы можно было понять, по какому правилу были созданы экземпляры.
- `PUT /api/v1/tasks/{id}` и `DELETE /api/v1/tasks/{id}` работают только с конкретным экземпляром. Редактирование или удаление всей серии намеренно не добавлено, чтобы не делать неявных массовых изменений.
- Введен лимит 366 экземпляров за запрос, чтобы защититься от случайной генерации большого количества задач.
- `scheduled_date` хранится как `DATE`, без времени и часового пояса, потому что периодичность привязана к календарным дням.
- `recurrence_group_id` хранится как `TEXT`: идентификатор генерируется в приложении стандартной библиотекой Go без дополнительной UUID-зависимости.

## Ограничения

- Нет отдельного API для редактирования всей серии.
- Нет отдельного API для удаления всей серии.
- `PUT` обновляет название, описание и статус выбранной задачи, но не пересчитывает расписание серии.
