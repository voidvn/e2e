---
id: architecture
title: Архитектура и API
---

# Архитектура S4S Backend

## Обзор архитектуры

S4S Backend построен по модульной архитектуре с использованием следующих ключевых компонентов:

- **Модульный монолит** - приложение разделено на логические модули, но развертывается как единое целое
- **Чистая архитектура** - разделение на слои (доставка, бизнес-логика, хранение)
- **RESTful API** - HTTP API с JSON как основным форматом данных
- **JWT аутентификация** - для защиты эндпоинтов

## Модули приложения

### 1. API (`/internal/modules/api`)
- Обработка HTTP-запросов
- Маршрутизация
- Middleware (аутентификация, логирование, CORS)

### 2. Аутентификация (`/internal/modules/auth`)
- Регистрация и аутентификация пользователей
- Управление JWT токенами
- Хранилище пользователей

### 3. Рабочие процессы (`/internal/modules/workflow`)
- Управление рабочими процессами
- Запуск и выполнение процессов
- Хранение истории выполнения

## Детализация API эндпоинтов

### 1. Аутентификация

#### Регистрация пользователя
```
POST /api/v1/auth/register
```
**Обработчик:** `authHandlers.Register`  
**Сервис:** `authServices.AuthService`  
**Репозиторий:** `authRepo.UserRepository`

#### Вход в систему
```
POST /api/v1/auth/login
```
**Обработчик:** `authHandlers.Login`  
**Сервис:** `authServices.AuthService`

---

### 2. Пользователи (требуется аутентификация)

#### Получение текущего пользователя
```
GET /api/v1/users/me
```
**Обработчик:** `handlers.UserHandler.GetCurrentUser`  
**Сервис:** `authServices.UserService`

#### Обновление данных пользователя
```
PUT /api/v1/users/me
```
**Обработчик:** `handlers.UserHandler.UpdateCurrentUser`  
**Сервис:** `authServices.UserService`

---

### 3. Рабочие процессы (требуется аутентификация)

#### Получение списка рабочих процессов
```
GET /api/v1/workflows
```
**Обработчик:** `handlers.WorkflowHandler.ListWorkflows`  
**Сервис:** `workflowServices.WorkflowService`

#### Создание рабочего процесса
```
POST /api/v1/workflows
```
**Обработчик:** `handlers.WorkflowHandler.CreateWorkflow`  
**Сервис:** `workflowServices.WorkflowService`

#### Получение рабочего процесса
```
GET /api/v1/workflows/:id
```
**Обработчик:** `handlers.WorkflowHandler.GetWorkflow`  
**Сервис:** `workflowServices.WorkflowService`

#### Запуск рабочего процесса
```
POST /api/v1/workflows/:id/run
```
**Обработчик:** `handlers.WorkflowHandler.RunWorkflow`  
**Сервис:** `workflowServices.WorkflowService`

## Поток данных

1. **HTTP Запрос** → `internal/modules/api/router.go`
   - Принимает запрос и определяет соответствующий обработчик

2. **Обработчик (Handler)** → `internal/modules/api/handlers/`
   - Валидирует входные данные
   - Вызывает соответствующий сервис
   - Обрабатывает ответ и ошибки

3. **Сервис (Service)** → `internal/modules/*/services/`
   - Содержит бизнес-логику
   - Координирует работу между репозиториями
   - Обрабатывает транзакции

4. **Репозиторий (Repository)** → `internal/modules/*/repository/`
   - Взаимодействует с базой данных
   - Выполняет CRUD операции
   - Преобразует данные между слоями

## Пример запроса

### Создание рабочего процесса

**Запрос:**
```http
POST /api/v1/workflows
Authorization: Bearer <jwt_token>
Content-Type: application/json

{
  "name": "Обработка заявки",
  "json": "{\"steps\":[{\"type\":\"http\",\"config\":{\"url\":\"https://api.example.com/process\"}}]}",
  "maxTimeout": 600,
  "retryCount": 3
}
```

**Обработка:**
1. `router.go` → Находит обработчик `WorkflowHandler.CreateWorkflow`
2. `workflow_handler.go` → Валидирует запрос и вызывает `WorkflowService.CreateWorkflow`
3. `workflow_service.go` → Создает запись через `WorkflowRepository`
4. `workflow_repository.go` → Сохраняет данные в PostgreSQL

## Зависимости

- **Веб-фреймворк:** Gin
- **ORM:** GORM
- **База данных:** PostgreSQL
- **Аутентификация:** JWT
- **Логирование:** Стандартная библиотека + кастомный middleware

## Масштабируемость

- Подготовка к горизонтальному масштабированию
- Возможность выноса фоновых задач в отдельные воркеры
- Кеширование на уровне приложения (планируется)

## Безопасность

- Валидация всех входящих данных
- Защита от SQL-инъекций через ORM
- Хеширование паролей с использованием bcrypt
- JWT с ограниченным временем жизни
- CORS политики

## Мониторинг

- Логирование всех входящих запросов
- Метрики производительности (планируется)
- Health-check эндпоинт `/api/v1/health`
