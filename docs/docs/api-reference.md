---
id: api-reference
title: Полный справочник API
---

# Полный справочник API S4S

## Аутентификация

### Регистрация пользователя
```http
POST /api/v1/auth/register
```

**Параметры запроса:**
```yaml
{
  "email": "user@example.com",
  "password": "securepassword123",
  "fullName": "Иван Иванов"
}
```

**Ответ:**
```yaml
{
  "id": "uuid-1234",
  "email": "user@example.com",
  "fullName": "Иван Иванов",
  "token": "jwt.token.here"
}
```

### Вход в систему
```http
POST /api/v1/auth/login
```

**Параметры запроса:**
```yaml
{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

## Пользователи

### Получение текущего пользователя
```http
GET /api/v1/users/me
Authorization: Bearer <token>
```

### Обновление профиля
```http
PUT /api/v1/users/me
Authorization: Bearer <token>
Content-Type: application/json

{
  "fullName": "Новое имя",
  "email": "new.email@example.com"
}
```

## Рабочие процессы (Workflows)

### Создание рабочего процесса
```http
POST /api/v1/workflows
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Обработка заявки",
  "description": "Автоматическая обработка входящих заявок",
  "nodes": [
    {
      "id": "node-1",
      "type": "trigger",
      "data": {
        "type": "webhook",
        "config": {
          "path": "/webhook/lead"
        }
      },
      "position": { "x": 100, "y": 200 }
    }
  ]
}
```

### Получение списка рабочих процессов
```http
GET /api/v1/workflows
Authorization: Bearer <token>
```

### Получение рабочего процесса
```http
GET /api/v1/workflows/{id}
Authorization: Bearer <token>
```

### Запуск рабочего процесса
```http
POST /api/v1/workflows/{id}/run
Authorization: Bearer <token>
Content-Type: application/json

{
  "data": {
    "lead": {
      "name": "Иван Иванов",
      "email": "lead@example.com",
      "phone": "+79001234567"
    }
  }
}
```

## Соединения (Connections)

### Получение списка соединений
```http
GET /api/v1/connections
Authorization: Bearer <token>
```

### Создание соединения
```http
POST /api/v1/connections
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "AmoCRM",
  "type": "amocrm",
  "credentials": {
    "clientId": "your-client-id",
    "clientSecret": "your-client-secret",
    "redirectUri": "https://your-app.com/callback"
  }
}
```

## Шаблоны (Templates)

### Получение списка шаблонов
```http
GET /api/v1/templates
Authorization: Bearer <token>
```

### Получение шаблона по ID
```http
GET /api/v1/templates/{id}
Authorization: Bearer <token>
```

## Настройки уведомлений

### Получение настроек уведомлений
```http
GET /api/v1/notifications/settings
Authorization: Bearer <token>
```

### Обновление настроек уведомлений
```http
PUT /api/v1/notifications/settings
Authorization: Bearer <token>
Content-Type: application/json

{
  "email": true,
  "push": false,
  "slack": true,
  "slackWebhookUrl": "https://hooks.slack.com/..."
}
```

## Модели данных

### Пользователь (User)
```yaml
User:
  type: object
  properties:
    id:
      type: string
      format: uuid
      example: "550e8400-e29b-41d4-a716-446655440000"
    email:
      type: string
      format: email
    fullName:
      type: string
    role:
      type: string
      enum: [user, admin]
    createdAt:
      type: string
      format: date-time
    updatedAt:
      type: string
      format: date-time
```

### Рабочий процесс (Workflow)
```yaml
Workflow:
  type: object
  properties:
    id:
      type: string
      format: uuid
    name:
      type: string
    description:
      type: string
    nodes:
      type: array
      items:
        $ref: '#/components/schemas/Node'
    isActive:
      type: boolean
      default: false
    createdAt:
      type: string
      format: date-time
    updatedAt:
      type: string
      format: date-time
```

### Узел (Node)
```yaml
Node:
  type: object
  properties:
    id:
      type: string
      example: "node-1"
    type:
      type: string
      enum: [trigger, action, logic, utility]
    data:
      type: object
      additionalProperties: true
    position:
      type: object
      properties:
        x:
          type: number
        y:
          type: number
```

## Коды ответов

- `200 OK` - Успешный запрос
- `201 Created` - Успешное создание ресурса
- `400 Bad Request` - Неверные параметры запроса
- `401 Unauthorized` - Требуется аутентификация
- `403 Forbidden` - Недостаточно прав
- `404 Not Found` - Ресурс не найден
- `500 Internal Server Error` - Внутренняя ошибка сервера

## Пагинация

Для эндпоинтов, возвращающих списки, поддерживается пагинация:

```http
GET /api/v1/workflows?page=1&limit=20
```

**Параметры запроса:**
- `page` - номер страницы (начиная с 1)
- `limit` - количество элементов на странице (по умолчанию 20, максимум 100)

**Ответ с пагинацией:**
```json
{
  "data": [],
  "pagination": {
    "total": 100,
    "count": 20,
    "perPage": 20,
    "currentPage": 1,
    "totalPages": 5
  }
}
```
