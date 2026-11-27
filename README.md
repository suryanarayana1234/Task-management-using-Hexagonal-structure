# Task Management REST API

A RESTful Task Management API built using **Golang, Echo Framework, PostgreSQL, and Hexagonal Architecture (Ports and Adapters)**.

## Project Overview

This application provides REST APIs to create, retrieve, update, and delete tasks.

The project follows Hexagonal Architecture to separate business logic from external infrastructure such as HTTP and PostgreSQL.

## Technologies Used

- **Go (Golang)** – Backend programming language
- **Echo v4** – REST API framework
- **PostgreSQL** – Relational database
- **pgx/v5** – PostgreSQL driver and connection pooling
- **godotenv** – Environment configuration
- **Hexagonal Architecture** – Application architecture

## Project Structure

```text
task-management/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── adapters/
│   │   ├── inbound/
│   │   │   └── http/
│   │   │       └── task_handler.go
│   │   │
│   │   └── outbound/
│   │       └── postgres/
│   │           ├── db/
│   │           │   └── connection.go
│   │           └── task_repository.go
│   │
│   ├── application/
│   │   └── task_service.go
│   │
│   ├── domain/
│   │   └── task.go
│   │
│   └── ports/
│       ├── inbound/
│       │   └── task_usecase.go
│       │
│       └── outbound/
│           └── task_repository.go
│
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Architecture

The application follows Hexagonal Architecture.

### Main Components

**1. Domain Layer**

Contains the core business entities, such as Task.

**2. Application Layer**

Contains business logic and task use cases.

**3. Inbound Port**

Defines the operations that the application exposes to inbound adapters.

**4. Outbound Port**

Defines repository interfaces required by the application.

**5. Inbound Adapter**

Uses Echo to handle HTTP requests and responses.

**6. Outbound Adapter**

Uses PostgreSQL to persist and retrieve task data.

### Application Flow

```text
Client
  |
  v
HTTP Handler (Echo)
  |
  v
Inbound Port
  |
  v
Application Service
  |
  v
Outbound Port
  |
  v
PostgreSQL Repository
  |
  v
PostgreSQL Database
```

## Database Setup

Create a PostgreSQL database:

```sql
CREATE DATABASE task_management;
```

Connect to the database and execute:

```sql
CREATE TABLE tasks (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
```

## Environment Configuration

Create a `.env` file in the project root:

```env
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_postgres_password
DB_NAME=Task
DB_SSLMODE=disable
```

Replace the database password with your PostgreSQL password.

## Installation

Clone the repository:

```bash
git clone https://github.com/YOUR_USERNAME/task-management.git
```

Navigate into the project:

```bash
cd task-management
```

Install dependencies:

```bash
go mod tidy
```

Configure the `.env` file.

Start the application:

```bash
go run ./cmd/api
```

The API will be available at:

```text
http://localhost:8080
```

## REST API Endpoints

| Method | Endpoint     | Description           |
| ------ | ------------ | --------------------- |
| POST   | `/tasks`     | Create a task         |
| GET    | `/tasks`     | Retrieve all tasks    |
| GET    | `/tasks/:id` | Retrieve a task by ID |
| PUT    | `/tasks/:id` | Update a task         |
| DELETE | `/tasks/:id` | Delete a task         |

## API Examples

### 1. Create Task

**POST** `/tasks`

Request:

```json
{
  "title": "Learn Golang",
  "description": "Learn Hexagonal Architecture",
  "completed": false
}
```

### 2. Get All Tasks

**GET** `/tasks`

### 3. Get Task By ID

**GET** `/tasks/1`

### 4. Update Task

**PUT** `/tasks/1`

Request:

```json
{
  "title": "Learn Advanced Golang",
  "description": "Build backend applications",
  "completed": true
}
```

### 5. Delete Task

**DELETE** `/tasks/1`

## Running the Application

```bash
go run ./cmd/api
```

## Learning Objectives

This project demonstrates:

- Golang backend development
- REST API development using Echo
- PostgreSQL database integration
- Hexagonal Architecture
- Ports and Adapters pattern
- Dependency Injection
- Repository Pattern
- Interface-based programming
- Mock repository unit testing
- Graceful server shutdown

## Future Improvements

- Authentication and authorization
- Pagination and filtering
- Database migrations
- Docker support
- API documentation using Swagger

## Author

Developed as a Golang backend development project to demonstrate REST API development and Hexagonal Architecture.
