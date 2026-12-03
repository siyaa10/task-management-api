# Task Management REST API

A RESTful API developed using **Go and the Gin Web Framework** to manage tasks through HTTP requests. This project demonstrates the fundamentals of REST API development, including routing, handlers, JSON binding, validation, middleware and testing.

## 1. Technologies Used

- **Go:** Backend programming language.
- **Gin:** Web framework for building REST APIs.
- **JSON:** Used for request and response data.
- **Postman:** Used for manual API testing.
- **Go httptest:** Used for automated testing.

## 2. Project Structure

```text
task-management-api/
│
├── main.go
├── go.mod
├── go.sum
│
├── models/
│   └── task.go
│
├── handlers/
│   ├── task.go
│   └── task_test.go
│
├── middleware/
│   └── logger.go
│
└── Evidence/
```

### Package Description

- **main.go:** Initializes the Gin router, registers middleware and defines API routes.
- **models/task.go:** Defines the Task structure and validation rules.
- **handlers/task.go:** Implements the five API handler functions.
- **handlers/task_test.go:** Contains automated tests for task creation and validation.
- **middleware/logger.go:** Implements custom middleware for logging incoming HTTP requests.

## 3. Features

- Create a new task.
- Retrieve all tasks.
- Retrieve a task using its ID.
- Update an existing task.
- Delete a task.
- Store task data using an in-memory slice.
- Validate JSON request data.
- Log incoming HTTP methods and URL paths using custom middleware.
- Handle invalid requests and non-existing tasks with appropriate HTTP status codes.

Each task contains:
- `id` – Unique task ID.
- `title` – Mandatory task title (minimum 3 characters).
- `description` – Task description.
- `completed` – Boolean value indicating task completion.

## 4. API Endpoints

**Base URL:** `http://localhost:8080/api/v1`

| HTTP Method | Endpoint | Description |
|---|---|---|
| GET | `/tasks` | Retrieve all tasks |
| GET | `/tasks/:id` | Retrieve a task by ID |
| POST | `/tasks` | Create a new task |
| PUT | `/tasks/:id` | Update an existing task |
| DELETE | `/tasks/:id` | Delete a task |

## 5. HTTP Status Codes

| Status Code | Description |
|---|---|
| 200 OK | Request successful |
| 201 Created | Task created successfully |
| 204 No Content | Task deleted successfully |
| 400 Bad Request | Invalid request data |
| 404 Not Found | Task does not exist |

## 6. Installation and Execution

**Prerequisite:** Go must be installed on your system.

Navigate to the project directory and install the dependencies:

```bash
go mod tidy
```

Start the application:

```bash
go run .
```

The API server will start at:

```text
http://localhost:8080
```

## 7. Testing

The API was manually tested using Postman to verify the five API operations, input validation and error handling.

Automated tests are implemented using Go's built-in `httptest` package.

Run the automated tests using:

```bash
go test ./...
```

The test cases verify successful task creation and rejection of invalid task titles.

## 8. Evidence

The `Evidence` folder contains screenshots demonstrating:

- Successful task creation.
- Retrieving all tasks.
- Updating an existing task.
- Invalid input validation.
- Handling non-existing tasks.
- Automated test execution.
- Custom middleware request logs.

## 9. Note

Task information is stored in an in-memory slice. Therefore, all task data is reset whenever the application restarts. No database is required for this implementation.