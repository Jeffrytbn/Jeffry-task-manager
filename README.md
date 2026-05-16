# Task Manager Fullstack

A modern fullstack Task Manager application built with **Angular 17+** and **Go Gin**, using **PostgreSQL** as the database. This project demonstrates clean REST API design, repository pattern, reactive forms, and a polished dark-mode UI.

---

## Tech Stack

| Layer      | Technology                          |
|------------|-------------------------------------|
| Frontend   | Angular 17+ (Standalone Components) |
| Backend    | Go 1.21+, Gin Framework             |
| Database   | PostgreSQL 15+                       |
| ORM        | GORM                                |
| API Style  | REST (JSON)                          |
| Monorepo   | Single repository, two directories   |

---

## Project Structure

```
task-manager-fullstack/
├── backend/
│   ├── main.go                 # Application entry point
│   ├── config/
│   │   └── database.go         # PostgreSQL connection + AutoMigrate
│   ├── models/
│   │   └── task.go             # Task entity + request DTOs
│   ├── repositories/
│   │   └── task_repository.go  # Interface + GORM implementation
│   ├── handlers/
│   │   └── task_handler.go     # HTTP handlers (CRUD)
│   ├── routes/
│   │   └── routes.go           # Route registration + DI wiring
│   ├── middleware/
│   │   └── cors.go             # CORS middleware
│   ├── utils/
│   │   └── response.go         # Response helpers + validation parser
│   ├── .env.example            # Environment variable template
│   └── go.mod
│
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   │   ├── core/services/  # TaskService (HttpClient)
│   │   │   ├── features/tasks/ # TaskList, TaskForm components
│   │   │   ├── shared/models/  # TypeScript interfaces
│   │   │   ├── app.component.ts
│   │   │   ├── app.config.ts
│   │   │   └── app.routes.ts
│   │   ├── environments/       # Dev & prod environment configs
│   │   └── styles.css          # Global design system
│   ├── angular.json
│   └── package.json
│
├── .gitignore
└── README.md
```

---

## Prerequisites

- **Go** 1.21 or higher — [Download](https://go.dev/dl/)
- **Node.js** 18+ and npm — [Download](https://nodejs.org/)
- **Angular CLI** 17+ — `npm install -g @angular/cli`
- **PostgreSQL** 15+ — [Download](https://www.postgresql.org/download/)

---

## Setup PostgreSQL

1. Install and start PostgreSQL.
2. Open your PostgreSQL client (psql, pgAdmin, DBeaver, etc.).
3. Create the database:

```sql
CREATE DATABASE task_manager_db;
```

4. The tables will be created automatically by GORM AutoMigrate when the backend starts.

---

## Environment Variables

Copy the example and fill in your credentials:

```bash
cd backend
cp .env.example .env
```

Edit `backend/.env`:

```dotenv
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=task_manager_db
DB_SSLMODE=disable
DB_TIMEZONE=Asia/Jakarta

ALLOWED_ORIGINS=http://localhost:4200
```

> ⚠️ **Never commit the `.env` file.** It is excluded in `.gitignore`.

---

## Running the Backend

```bash
cd backend
go mod tidy       # Download dependencies
go run main.go    # Start on http://localhost:8080
```

You should see:
```
[DATABASE] PostgreSQL connected & migrated successfully
[MAIN] Task Manager API starting on port 8080
```

---

## Running the Frontend

```bash
cd frontend
npm install       # Install dependencies
ng serve          # Start on http://localhost:4200
```

Open **http://localhost:4200** in your browser.

---

## API Endpoints

Base URL: `http://localhost:8080`

| Method   | Endpoint          | Description        |
|----------|-------------------|--------------------|
| `GET`    | `/api/tasks`      | Get all tasks      |
| `GET`    | `/api/tasks/:id`  | Get task by ID     |
| `POST`   | `/api/tasks`      | Create a new task  |
| `PUT`    | `/api/tasks/:id`  | Update a task      |
| `DELETE` | `/api/tasks/:id`  | Delete a task      |
| `GET`    | `/health`         | Health check       |

---

## Request & Response Examples

### Create Task

**Request:**
```http
POST /api/tasks
Content-Type: application/json

{
  "title": "Setup PostgreSQL",
  "description": "Install and configure PostgreSQL for the project",
  "status": "pending"
}
```

**Success Response (201):**
```json
{
  "success": true,
  "message": "Task created successfully",
  "data": {
    "id": 1,
    "title": "Setup PostgreSQL",
    "description": "Install and configure PostgreSQL for the project",
    "status": "pending",
    "created_at": "2026-05-15T08:00:00Z"
  }
}
```

### Validation Error Response (400):
```json
{
  "success": false,
  "message": "Validation failed",
  "errors": [
    { "field": "title", "message": "title is required" }
  ]
}
```

### Not Found Response (404):
```json
{
  "success": false,
  "message": "Task not found"
}
```

### Get All Tasks

**Request:**
```http
GET /api/tasks
```

**Response (200):**
```json
{
  "success": true,
  "message": "Tasks retrieved successfully",
  "data": [
    {
      "id": 1,
      "title": "Setup PostgreSQL",
      "description": "Install and configure PostgreSQL",
      "status": "done",
      "created_at": "2026-05-15T08:00:00Z"
    }
  ]
}
```

### Update Task

**Request:**
```http
PUT /api/tasks/1
Content-Type: application/json

{
  "status": "done"
}
```

### Delete Task

**Request:**
```http
DELETE /api/tasks/1
```

---

## Valid Task Statuses

| Value         | Label       |
|---------------|-------------|
| `pending`     | Pending     |
| `in_progress` | In Progress |
| `done`        | Done        |

---

## Frontend Features

- ✅ Task list with status filter tabs (All / Pending / In Progress / Done)
- ✅ Create and edit tasks with reactive forms
- ✅ Client-side validation (title required, min 3 chars)
- ✅ Delete confirmation modal
- ✅ Loading skeleton states
- ✅ Error state with retry button
- ✅ Empty state with helpful message
- ✅ Responsive dark-mode UI
- ✅ Staggered card animations

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| `Failed to connect to PostgreSQL` | Ensure PostgreSQL is running and `.env` credentials are correct |
| `CORS error in browser` | Check `ALLOWED_ORIGINS` in `.env` matches your frontend URL |
| Frontend shows "Failed to load tasks" | Make sure backend is running on port 8080 |
| `ng serve` fails | Run `npm install` first, ensure Angular CLI is installed |
| `go mod tidy` fails | Ensure Go 1.21+ is installed and `$GOPATH` is configured |

---

## Notes for Reviewer

- **Architecture**: Backend follows **repository pattern** — handler → repository → database. Business logic is separated from HTTP handling.
- **Response contract**: Every API response includes `success`, `message`, and either `data` or `errors`. Validation errors return per-field detail.
- **CORS**: Configured via environment variable, not hardcoded.
- **No hardcoded credentials**: All database config comes from `.env`.
- **AutoMigrate**: Tables are created/updated automatically on startup — no manual SQL needed.
- **Frontend**: Uses Angular 17 **standalone components** with lazy-loaded routes. All HTTP calls go through `TaskService` — no `HttpClient` in components.
