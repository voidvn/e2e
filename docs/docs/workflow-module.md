---
id: workflow-module
title: Workflow Module
sidebar_label: Workflow Module
description: Documentation for the Workflow module
---

# Workflow Module

The Workflow module provides a flexible workflow automation system that allows users to create, manage, and execute automated workflows. It supports various node types including HTTP requests, email sending, webhooks, delays, and conditional logic.

## Core Components

### Models

#### Workflow
Represents a workflow definition with the following fields:
- `ID`: Unique identifier (UUID)
- `UserID`: Owner of the workflow
- `Name`: Workflow name
- `JSON`: Workflow definition in JSON format
- `Active`: Whether the workflow is active
- `MaxTimeout`: Maximum execution time in seconds (default: 300)
- `RetryCount`: Number of retry attempts (default: 3)
- `RetryDelay`: Delay between retries in seconds (default: 60)
- `TriggerType`: Type of trigger for the workflow
- `TotalExecutions`: Total number of executions
- `SuccessCount`: Number of successful executions
- `ErrorCount`: Number of failed executions
- `CreatedAt`: Creation timestamp
- `UpdatedAt`: Last update timestamp

#### Execution
Tracks workflow executions with:
- `ID`: Unique identifier (UUID)
- `WorkflowID`: Reference to the workflow
- `Status`: Execution status (pending/running/success/failed)
- `IsTest`: Whether it's a test execution
- `StartedAt`: When execution started
- `EndedAt`: When execution completed
- `DurationSeconds`: Total execution time in seconds
- `ErrorMessage`: Error message if execution failed
- `Log`: Execution log

### Services

#### WorkflowService
Main service for workflow management:
- Create, read, update, and delete workflows
- Execute workflows (sync/async)
- List workflows with pagination and filtering
- Handle workflow execution logic

#### ExecutionService
Manages workflow executions:
- Get execution details
- List executions with filtering
- Delete executions

### Repositories

#### WorkflowRepository
Handles data access for workflows:
- CRUD operations for workflows
- Increment execution counters
- List workflows with filters

#### ExecutionRepository
Manages execution data:
- CRUD operations for executions
- List executions with filters

## API Endpoints

### Workflows
- `POST /api/workflows` - Create a new workflow
- `GET /api/workflows` - List workflows
- `GET /api/workflows/:id` - Get workflow details
- `PUT /api/workflows/:id` - Update workflow
- `DELETE /api/workflows/:id` - Delete workflow
- `POST /api/workflows/:id/execute` - Execute workflow
- `POST /api/workflows/:id/test` - Test workflow

### Executions
- `GET /api/executions` - List executions
- `GET /api/executions/:id` - Get execution details
- `DELETE /api/executions/:id` - Delete execution

## Node Types

The workflow engine supports the following node types:

1. **HTTP Request**
   - Makes HTTP/HTTPS requests
   - Supports all standard methods (GET, POST, PUT, etc.)
   - Handles headers and JSON body

2. **Email**
   - Sends emails using SMTP
   - Supports HTML content and attachments

3. **Webhook**
   - Triggers external webhooks
   - Supports custom headers and payload

4. **Delay**
   - Adds a delay in the workflow
   - Configurable duration

5. **Conditional (If)**
   - Implements conditional logic
   - Supports complex conditions

## Example Workflow

```json
{
  "nodes": [
    {
      "id": "trigger",
      "type": "trigger",
      "data": {},
      "position": { "x": 100, "y": 100 }
    },
    {
      "id": "http1",
      "type": "http_request",
      "data": {
        "method": "GET",
        "url": "https://api.example.com/data",
        "headers": {
          "Authorization": "Bearer {{.token}}"
        }
      },
      "position": { "x": 300, "y": 100 }
    },
    {
      "id": "email1",
      "type": "email",
      "data": {
        "to": "user@example.com",
        "subject": "Workflow Completed",
        "body": "The workflow has completed successfully!"
      },
      "position": { "x": 500, "y": 100 }
    }
  ],
  "edges": [
    { "source": "trigger", "target": "http1" },
    { "source": "http1", "target": "email1" }
  ]
}
```

## Error Handling

- Failed workflow executions are automatically retried based on configuration
- Detailed error messages are stored in the execution log
- Failed executions can be inspected and retried manually

## Best Practices

1. Always test workflows with the test endpoint before activating them
2. Set appropriate timeouts for HTTP requests
3. Use environment variables for sensitive data
4. Monitor execution logs regularly
5. Implement proper error handling in your workflow nodes

## Limitations

- Maximum workflow execution time is 300 seconds by default (configurable)
- Maximum 1000 workflows per user (configurable via subscription)
- Webhook payloads are limited to 1MB

## Security Considerations

- All HTTP requests are made server-side
- Sensitive data should be stored in environment variables
- Webhook URLs should use HTTPS
- Implement proper authentication for webhook endpoints
