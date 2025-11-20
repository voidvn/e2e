# Модели данных S4S Backend

## 1. Пользователь (User)

### Описание
Основная сущность, представляющая пользователя системы.

### Поля
- **id**: `UUID` - Уникальный идентификатор
- **email**: `string` - Электронная почта (уникальная)
- **password_hash**: `string` - Хеш пароля (bcrypt)
- **full_name**: `string` - Полное имя пользователя
- **role**: `enum` - Роль в системе (user, admin)
- **is_active**: `boolean` - Активен ли пользователь
- **last_login_at**: `datetime` - Время последнего входа
- **email_verified_at**: `datetime` - Время подтверждения email
- **created_at**: `datetime` - Время создания
- **updated_at**: `datetime` - Время последнего обновления

### Связи
- Имеет много `Workflow`
- Имеет много `Connection`
- Имеет много `Template` (как создатель)

## 2. Рабочий процесс (Workflow)

### Описание
Автоматизированный процесс, состоящий из узлов.

### Поля
- **id**: `UUID` - Уникальный идентификатор
- **user_id**: `UUID` - Владелец (связь с User)
- **name**: `string` - Название процесса
- **description**: `string` - Описание
- **is_active**: `boolean` - Активен ли процесс
- **created_at**: `datetime`
- **updated_at**: `datetime`

### Связи
- Принадлежит `User`
- Имеет много `WorkflowNode`
- Имеет много `WorkflowExecution`

## 3. Узел рабочего процесса (WorkflowNode)

### Описание
Отдельный узел в рабочем процессе.

### Поля
- **id**: `UUID`
- **workflow_id**: `UUID` - Родительский процесс
- **node_id**: `string` - Идентификатор узла в рамках процесса
- **type**: `enum` - Тип узла (trigger, action, logic, utility)
- **data**: `JSON` - Конфигурация узла
- **position_x**: `integer` - Позиция X на холсте
- **position_y**: `integer` - Позиция Y на холсте
- **created_at**: `datetime`
- **updated_at**: `datetime`

### Пример данных узла (data)
```json
{
  "type": "http_request",
  "config": {
    "method": "POST",
    "url": "https://api.example.com/endpoint",
    "headers": {
      "Content-Type": "application/json"
    },
    "body": {
      "key": "value"
    }
  }
}
```

## 4. Выполнение рабочего процесса (WorkflowExecution)

### Описание
Запись о выполнении рабочего процесса.

### Поля
- **id**: `UUID`
- **workflow_id**: `UUID` - Ссылка на рабочий процесс
- **status**: `enum` - Статус выполнения (pending, running, completed, failed)
- **input_data**: `JSON` - Входные данные
- **output_data**: `JSON` - Результаты выполнения
- **error_message**: `string` - Сообщение об ошибке (если есть)
- **started_at**: `datetime` - Время начала
- **completed_at**: `datetime` - Время завершения
- **created_at**: `datetime`

## 5. Соединение (Connection)

### Описание
Внешние подключения к сервисам.

### Поля
- **id**: `UUID`
- **user_id**: `UUID` - Владелец
- **name**: `string` - Название подключения
- **type**: `string` - Тип сервиса (slack, telegram, etc.)
- **credentials**: `JSON` - Учетные данные
- **is_active**: `boolean` - Активно ли подключение
- **last_used_at**: `datetime` - Последнее использование
- **created_at**: `datetime`
- **updated_at**: `datetime`

### Пример credentials
```json
{
  "api_key": "your-api-key-here",
  "webhook_url": "https://hooks.slack.com/..."
}
```

## 6. Шаблон (Template)

### Описание
Шаблоны рабочих процессов для быстрого создания.

### Поля
- **id**: `UUID`
- **name**: `string` - Название шаблона
- **description**: `string` - Описание
- **category**: `string` - Категория
- **thumbnail_url**: `string` - Ссылка на превью
- **workflow_data**: `JSON` - Данные рабочего процесса
- **is_public**: `boolean` - Публичный ли шаблон
- **created_by**: `UUID` - Создатель (User)
- **created_at**: `datetime`
- **updated_at**: `datetime`

## Диаграмма связей

```mermaid
erDiagram
    USER ||--o{ WORKFLOW : "создал"
    USER ||--o{ CONNECTION : "имеет"
    USER ||--o{ TEMPLATE : "создал"
    WORKFLOW ||--o{ WORKFLOW_NODE : "содержит"
    WORKFLOW ||--o{ WORKFLOW_EXECUTION : "имеет"
    
    USER {
        uuid id
        string email
        string password_hash
        string full_name
        string role
        boolean is_active
        datetime last_login_at
        datetime email_verified_at
        datetime created_at
        datetime updated_at
    }
    
    WORKFLOW {
        uuid id
        uuid user_id
        string name
        text description
        boolean is_active
        datetime created_at
        datetime updated_at
    }
    
    WORKFLOW_NODE {
        uuid id
        uuid workflow_id
        string node_id
        string type
        jsonb data
        integer position_x
        integer position_y
        datetime created_at
        datetime updated_at
    }
    
    WORKFLOW_EXECUTION {
        uuid id
        uuid workflow_id
        string status
        jsonb input_data
        jsonb output_data
        text error_message
        datetime started_at
        datetime completed_at
        datetime created_at
    }
    
    CONNECTION {
        uuid id
        uuid user_id
        string name
        string type
        jsonb credentials
        boolean is_active
        datetime last_used_at
        datetime created_at
        datetime updated_at
    }
    
    TEMPLATE {
        uuid id
        string name
        text description
        string category
        string thumbnail_url
        jsonb workflow_data
        boolean is_public
        uuid created_by
        datetime created_at
        datetime updated_at
    }
```

## Индексы

### Основные индексы
1. `users.email` - для быстрого поиска по email
2. `workflows.user_id` - для фильтрации процессов по пользователю
3. `workflow_nodes.workflow_id` - для быстрой загрузки узлов процесса
4. `workflow_executions.workflow_id` - для истории выполнений
5. `connections.user_id` - для доступа к подключениям пользователя

## Рекомендации по работе с моделями

1. **Создание пользователя**
```go
user := &models.User{
    Email:    "user@example.com",
    FullName: "Иван Иванов",
    Role:     "user",
}
user.SetPassword("securepassword123")
db.Create(user)
```

2. **Создание рабочего процесса**
```go
workflow := &models.Workflow{
    UserID:      user.ID,
    Name:       "Мой первый процесс",
    IsActive:   true,
}
db.Create(workflow)
```

3. **Добавление узла в процесс**
```go
node := &models.WorkflowNode{
    WorkflowID: workflow.ID,
    NodeID:     "node-1",
    Type:       "http_request",
    Data:       map[string]interface{}{
        "url": "https://api.example.com",
        "method": "POST",
    },
    PositionX: 100,
    PositionY: 200,
}
db.Create(node)
```

## Миграции

Все изменения структуры БД должны выполняться через миграции. Пример миграции:

```go
// Создание таблицы пользователей
db.Exec(`
    CREATE TABLE IF NOT EXISTS users (
        id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
        email VARCHAR(255) UNIQUE NOT NULL,
        -- остальные поля
    );
    CREATE INDEX idx_users_email ON users(email);
`)
```

## Оптимизация запросов

1. Используйте жадную загрузку для связанных сущностей:
```go
// Плохо
var workflow models.Workflow
db.First(&workflow, id)
// Отдельный запрос для загрузки узлов
db.Model(&workflow).Related(&workflow.Nodes)

// Хорошо
var workflow models.Workflow
db.Preload("Nodes").First(&workflow, id)
```

2. Выбирайте только нужные поля:
```go
db.Select("id, name, email").Find(&users)
```

3. Используйте батчинги для массовых операций:
```go
// Вместо цикла с отдельными вставками
var users []*User
// ... заполнение users ...
db.CreateInBatches(users, 100) // Вставляем по 100 записей за раз
```
