# Task Service Microservice

A Go-based microservice for managing tasks in a distributed task management system. This service provides RESTful API endpoints for creating, reading, updating, and deleting tasks with authentication middleware.

## 🚀 Features

- **RESTful API**: Full CRUD operations for tasks
- **Authentication**: JWT-based authentication middleware
- **SQLite Database**: Lightweight, file-based database storage
- **Go Modules**: Modern Go dependency management
- **Microservice Architecture**: Designed for distributed systems

## 📋 Prerequisites

- Go 1.21 or higher
- SQLite3 (included with Go)

## 🛠️ Installation

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd task-service
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Run the service**
   ```bash
   go run cmd/main.go
   ```

The service will start on `http://localhost:8080` by default.

## 🏗️ Project Structure

```
task-service/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── database/
│   │   └── database.go      # Database connection and setup
│   ├── handlers/
│   │   └── tasks.go         # HTTP request handlers
│   ├── middleware/
│   │   └── auth.go          # Authentication middleware
│   └── models/
│       └── task.go          # Data models and structures
├── pkg/                     # Public packages (if any)
├── go.mod                   # Go module dependencies
├── go.sum                   # Go module checksums
└── README.md               # This file
```

## 🔌 API Endpoints

### Authentication
All endpoints require a valid JWT token in the `Authorization` header:
```
Authorization: Bearer <your-jwt-token>
```

### Task Operations

#### Create Task
```http
POST /tasks
Content-Type: application/json

{
  "title": "Complete project documentation",
  "description": "Write comprehensive documentation for the task service",
  "status": "pending",
  "priority": "high",
  "due_date": "2024-12-31T23:59:59Z"
}
```

#### Get All Tasks
```http
GET /tasks
```

#### Get Task by ID
```http
GET /tasks/{id}
```

#### Update Task
```http
PUT /tasks/{id}
Content-Type: application/json

{
  "title": "Updated task title",
  "status": "in_progress"
}
```

#### Delete Task
```http
DELETE /tasks/{id}
```

## 🗄️ Database Schema

The service uses SQLite with the following table structure:

```sql
CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT,
    status TEXT DEFAULT 'pending',
    priority TEXT DEFAULT 'medium',
    due_date DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## 🔐 Authentication

The service includes JWT-based authentication middleware. To use protected endpoints:

1. Obtain a valid JWT token from your authentication service
2. Include the token in the `Authorization` header
3. The middleware will validate the token before processing requests

## 🧪 Testing

Run the tests:
```bash
go test ./...
```

## 🚀 Deployment

### Local Development
```bash
go run cmd/main.go
```

### Build Binary
```bash
go build -o task-service cmd/main.go
./task-service
```

### Docker (if needed)
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o task-service cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/task-service .
CMD ["./task-service"]
```

## 📝 Environment Variables

The service can be configured using environment variables:

- `PORT`: Server port (default: 8080)
- `DB_PATH`: Database file path (default: tasks.db)
- `JWT_SECRET`: Secret key for JWT validation

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

If you encounter any issues or have questions:

1. Check the [Issues](https://github.com/your-repo/issues) page
2. Create a new issue with detailed information
3. Contact the development team

## 🔄 Version History

- **v1.0.0** - Initial release with basic CRUD operations
- Basic task management functionality
- JWT authentication middleware
- SQLite database integration

---

**Built with ❤️ using Go**
