---
id: authentication
title: Authentication
---

# Authentication API

## Register a New User

```http
POST /api/v1/auth/register
```

**Request Body**

```json
{
  "username": "user@example.com",
  "password": "securepassword123",
  "name": "John Doe"
}
```

**Response**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "username": "user@example.com",
  "name": "John Doe",
  "created_at": "2023-11-20T10:30:00Z"
}
```

## Login

```http
POST /api/v1/auth/login
```

**Request Body**

```json
{
  "username": "user@example.com",
  "password": "securepassword123"
}
```

**Response**

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "bearer",
  "expires_in": 3600
}
```

## Using the Access Token

Include the access token in the `Authorization` header for protected endpoints:

```
Authorization: Bearer <access_token>
```

## Error Responses

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 400 | INVALID_CREDENTIALS | Invalid username or password |
| 400 | VALIDATION_ERROR | Request validation failed |
| 409 | USER_EXISTS | Username already exists |
| 500 | INTERNAL_ERROR | Internal server error |
