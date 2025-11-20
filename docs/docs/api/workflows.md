---
id: workflows
title: Управление рабочими процессами
---

# API Рабочих процессов (Workflows)

## Создание рабочего процесса

```http
POST /api/v1/workflows
```

**Заголовки**

```
Authorization: Bearer <ваш_токен_доступа>
Content-Type: application/json
```

**Параметры запроса**

| Параметр | Тип | Обязательное | Описание |
|----------|------|--------------|-----------|
| name | string | Да | Название рабочего процесса |
| json | string | Да | JSON-определение рабочего процесса |
| maxTimeout | integer | Нет | Максимальное время выполнения в секундах (по умолчанию: 300) |
| retryCount | integer | Нет | Количество повторных попыток при ошибке (по умолчанию: 3) |
| retryDelay | integer | Нет | Задержка между попытками в секундах (по умолчанию: 60) |

**Пример запроса**

```json
{
  "name": "Обработка заявки",
  "json": "{\"steps\":[{\"type\":\"http\",\"config\":{\"url\":\"https://api.example.com/process\"}}]}",
  "maxTimeout": 600,
  "retryCount": 5,
  "retryDelay": 30
}
```

**Успешный ответ (201 Created)**

```json
{
  "id": "a1b2c3d4-e5f6-7890-g1h2-i3j4k5l6m7n8",
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Обработка заявки",
  "json": "{\"steps\":[{\"type\":\"http\",\"config\":{\"url\":\"https://api.example.com/process\"}}]}",
  "active": false,
  "maxTimeout": 600,
  "retryCount": 5,
  "retryDelay": 30,
  "triggerType": "manual",
  "totalExecutions": 0,
  "successCount": 0,
  "errorCount": 0,
  "createdAt": "2023-11-20T10:30:00Z",
  "updatedAt": "2023-11-20T10:30:00Z"
}
```

## Получение списка рабочих процессов

```http
GET /api/v1/workflows?page=1&limit=10&active=true
```

**Параметры запроса**

| Параметр | Тип | Обязательное | Описание |
|----------|------|--------------|-----------|
| page | integer | Нет | Номер страницы (по умолчанию: 1) |
| limit | integer | Нет | Количество записей на странице (по умолчанию: 10, максимум: 100) |
| active | boolean | Нет | Фильтр по активным/неактивным процессам |

**Успешный ответ (200 OK)**

```json
{
  "data": [
    {
      "id": "a1b2c3d4-e5f6-7890-g1h2-i3j4k5l6m7n8",
      "name": "Обработка заявки",
      "active": true,
      "totalExecutions": 42,
      "successCount": 40,
      "errorCount": 2,
      "createdAt": "2023-11-20T10:30:00Z",
      "updatedAt": "2023-11-20T15:45:00Z"
    }
  ],
  "pagination": {
    "total": 1,
    "page": 1,
    "limit": 10,
    "totalPages": 1
  }
}
```

## Получение рабочего процесса по ID

```http
GET /api/v1/workflows/{id}
```

**Параметры пути**

| Параметр | Тип | Описание |
|----------|------|-----------|
| id | string | Уникальный идентификатор рабочего процесса |

**Успешный ответ (200 OK)**

```json
{
  "id": "a1b2c3d4-e5f6-7890-g1h2-i3j4k5l6m7n8",
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Обработка заявки",
  "json": "{\"steps\":[{\"type\":\"http\",\"config\":{\"url\":\"https://api.example.com/process\"}}]}",
  "active": true,
  "maxTimeout": 600,
  "retryCount": 5,
  "retryDelay": 30,
  "triggerType": "manual",
  "totalExecutions": 42,
  "successCount": 40,
  "errorCount": 2,
  "createdAt": "2023-11-20T10:30:00Z",
  "updatedAt": "2023-11-20T15:45:00Z"
}
```

## Обновление рабочего процесса

```http
PUT /api/v1/workflows/{id}
```

**Параметры пути**

| Параметр | Тип | Описание |
|----------|------|-----------|
| id | string | Уникальный идентификатор рабочего процесса |

**Параметры запроса**

| Параметр | Тип | Обязательное | Описание |
|----------|------|--------------|-----------|
| name | string | Нет | Название рабочего процесса |
| json | string | Нет | JSON-определение рабочего процесса |
| active | boolean | Нет | Активен ли процесс |
| maxTimeout | integer | Нет | Максимальное время выполнения в секундах |
| retryCount | integer | Нет | Количество повторных попыток при ошибке |
| retryDelay | integer | Нет | Задержка между попытками в секундах |

**Успешный ответ (200 OK)**

```json
{
  "id": "a1b2c3d4-e5f6-7890-g1h2-i3j4k5l6m7n8",
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Обновленное название процесса",
  "json": "{\"steps\":[{\"type\":\"http\",\"config\":{\"url\":\"https://api.example.com/updated-endpoint\"}}]}",
  "active": true,
  "maxTimeout": 900,
  "retryCount": 3,
  "retryDelay": 60,
  "triggerType": "manual",
  "totalExecutions": 42,
  "successCount": 40,
  "errorCount": 2,
  "createdAt": "2023-11-20T10:30:00Z",
  "updatedAt": "2023-11-20T16:30:00Z"
}
```

## Запуск рабочего процесса

```http
POST /api/v1/workflows/{id}/run
```

**Параметры пути**

| Параметр | Тип | Описание |
|----------|------|-----------|
| id | string | Уникальный идентификатор рабочего процесса |

**Параметры запроса**

| Параметр | Тип | Обязательное | Описание |
|----------|------|--------------|-----------|
| testData | object | Нет | Тестовые данные для выполнения процесса |

**Пример запроса**

```json
{
  "testData": {
    "orderId": "12345",
    "customerEmail": "customer@example.com"
  }
}
```

**Успешный ответ (202 Accepted)**

```json
{
  "executionId": "b2c3d4e5-f6g7-8901-h2i3-j4k5l6m7n8o9",
  "workflowId": "a1b2c3d4-e5f6-7890-g1h2-i3j4k5l6m7n8",
  "status": "pending",
  "startedAt": "2023-11-20T17:00:00Z"
}
```

## Удаление рабочего процесса

```http
DELETE /api/v1/workflows/{id}
```

**Параметры пути**

| Параметр | Тип | Описание |
|----------|------|-----------|
| id | string | Уникальный идентификатор рабочего процесса |

**Успешный ответ (204 No Content)**

## Коды ошибок

| HTTP Код | Код ошибки | Описание |
|----------|------------|-----------|
| 400 | VALIDATION_ERROR | Ошибка валидации данных |
| 401 | UNAUTHORIZED | Необходима аутентификация |
| 403 | FORBIDDEN | Доступ запрещен |
| 404 | WORKFLOW_NOT_FOUND | Рабочий процесс не найден |
| 409 | WORKFLOW_ACTIVE | Невозможно удалить активный процесс |
| 500 | INTERNAL_ERROR | Внутренняя ошибка сервера |

## Формат JSON-определения рабочего процесса

```json
{
  "steps": [
    {
      "id": "step1",
      "type": "http",
      "config": {
        "method": "POST",
        "url": "https://api.example.com/process",
        "headers": {
          "Content-Type": "application/json",
          "Authorization": "Bearer ${secrets.API_KEY}"
        },
        "body": {
          "orderId": "${input.orderId}",
          "customer": "${input.customerEmail}"
        }
      },
      "onSuccess": "step2",
      "onError": "handleError"
    },
    {
      "id": "step2",
      "type": "database",
      "config": {
        "operation": "update",
        "table": "orders",
        "where": {
          "id": "${input.orderId}"
        },
        "data": {
          "status": "processed",
          "processedAt": "${now}"
        }
      }
    },
    {
      "id": "handleError",
      "type": "notification",
      "config": {
        "channel": "email",
        "to": "admin@example.com",
        "subject": "Ошибка обработки заказа",
        "message": "Не удалось обработать заказ ${input.orderId}"
      }
    }
  ]
}
```

### Поддерживаемые типы шагов

1. **http** - HTTP-запрос
   - Поддерживаемые методы: GET, POST, PUT, PATCH, DELETE
   - Поддерживается передача заголовков и тела запроса

2. **database** - Операции с базой данных
   - Поддерживаемые операции: create, read, update, delete
   - Поддерживаются параметризованные запросы

3. **notification** - Отправка уведомлений
   - Поддерживаемые каналы: email, sms, webhook
   - Шаблонизация сообщений

### Переменные и шаблоны

- `${input.*}` - доступ к входным данным
- `${output.stepId.*}` - доступ к результатам выполнения предыдущих шагов
- `${secrets.*}` - доступ к защищенным данным
- `${now}` - текущая дата и время
- `${uuid}` - генерация UUID

### Обработка ошибок

- Каждый шаг может определять обработчики `onSuccess` и `onError`
- Поддерживается условное выполнение шагов
- Возможность повторных попыток при ошибках
