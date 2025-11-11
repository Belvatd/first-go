# First Go - Clean Architecture API with Supabase

A RESTful API built with Go, following Clean Architecture principles and integrated with Supabase.

## 🏗️ Architecture

This project follows Clean Architecture principles with clear separation of concerns:

```
first-go/
├── cmd/
│   └── api/              # Application entry point
├── config/               # Configuration management
├── internal/
│   ├── domain/          # Business entities and interfaces (Enterprise Business Rules)
│   ├── usecase/         # Business logic (Application Business Rules)
│   ├── repository/      # Data access implementations (Interface Adapters)
│   └── delivery/
│       └── http/        # HTTP handlers and routes (Frameworks & Drivers)
├── pkg/
│   └── supabase/        # Supabase client wrapper
├── .env.example         # Environment variables template
├── .gitignore
├── go.mod
└── README.md
```

### Layer Responsibilities

- **Domain Layer**: Contains business entities (`User`) and repository interfaces. No dependencies on other layers.
- **Usecase Layer**: Implements business logic and orchestrates data flow. Depends only on the domain layer.
- **Repository Layer**: Implements data persistence using Supabase. Implements interfaces defined in the domain layer.
- **Delivery Layer**: Handles HTTP requests/responses using Gin framework. Depends on usecase layer.

## 📋 Prerequisites

- Go 1.21 or higher
- Supabase account and project
- Git

## 🚀 Getting Started

### 1. Clone the Repository

```bash
git clone <your-repo-url>
cd first-go
```

### 2. Set Up Supabase

1. Create a new project at [supabase.com](https://supabase.com)
2. Go to the SQL Editor and run this query to create the users table:

```sql
-- Create users table
CREATE TABLE users (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create updated_at trigger
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

3. Get your Supabase URL and anon key from Project Settings > API

### 3. Configure Environment

```bash
cp .env.example .env
```

Edit `.env` and add your Supabase credentials:

```env
PORT=8080
ENV=development

SUPABASE_URL=https://your-project.supabase.co
SUPABASE_KEY=your-anon-key
```

### 4. Install Dependencies

```bash
go mod download
```

### 5. Run the Application

```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## 📡 API Endpoints

### Health Check

```bash
GET /health
```

Response:
```json
{
  "status": "ok"
}
```

### User Management

#### Create User

```bash
POST /api/v1/users
Content-Type: application/json

{
  "email": "john@example.com",
  "name": "John Doe"
}
```

Response (201 Created):
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "email": "john@example.com",
  "name": "John Doe",
  "created_at": "2025-11-10T10:00:00Z",
  "updated_at": "2025-11-10T10:00:00Z"
}
```

#### Get All Users

```bash
GET /api/v1/users
```

Response (200 OK):
```json
[
  {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "email": "john@example.com",
    "name": "John Doe",
    "created_at": "2025-11-10T10:00:00Z",
    "updated_at": "2025-11-10T10:00:00Z"
  }
]
```

#### Get User by ID

```bash
GET /api/v1/users/{id}
```

Response (200 OK):
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "email": "john@example.com",
  "name": "John Doe",
  "created_at": "2025-11-10T10:00:00Z",
  "updated_at": "2025-11-10T10:00:00Z"
}
```

#### Update User

```bash
PUT /api/v1/users/{id}
Content-Type: application/json

{
  "email": "newemail@example.com",
  "name": "John Updated"
}
```

Response (200 OK):
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "email": "newemail@example.com",
  "name": "John Updated",
  "created_at": "2025-11-10T10:00:00Z",
  "updated_at": "2025-11-10T10:30:00Z"
}
```

#### Delete User

```bash
DELETE /api/v1/users/{id}
```

Response (200 OK):
```json
{
  "message": "User deleted successfully"
}
```

## 🧪 Testing the API

Using cURL:

```bash
# Create a user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","name":"Test User"}'

# Get all users
curl http://localhost:8080/api/v1/users

# Get user by ID
curl http://localhost:8080/api/v1/users/{user-id}

# Update user
curl -X PUT http://localhost:8080/api/v1/users/{user-id} \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Name"}'

# Delete user
curl -X DELETE http://localhost:8080/api/v1/users/{user-id}
```

## 🏛️ Design Principles

### Clean Architecture Benefits

1. **Independent of Frameworks**: Business rules don't depend on Gin or Supabase
2. **Testable**: Business logic can be tested without UI, database, or external services
3. **Independent of UI**: Can easily add GraphQL, gRPC, or other delivery mechanisms
4. **Independent of Database**: Can swap Supabase for PostgreSQL, MySQL, etc.
5. **Independent of External Services**: Business rules don't know about the outside world

### Dependency Rule

Dependencies point inward:
- **Delivery** → **Usecase** → **Domain**
- **Repository** → **Domain**

The domain layer has no dependencies and contains pure business logic.

## 📁 Project Structure Details

### `/cmd/api`
Application entry point. Handles dependency injection and server initialization.

### `/config`
Configuration loading from environment variables.

### `/internal/domain`
- `user.go`: User entity and repository interface
- `errors.go`: Domain-level errors

### `/internal/usecase`
- `user_usecase.go`: Business logic for user operations

### `/internal/repository`
- `user_repository.go`: Supabase implementation of UserRepository

### `/internal/delivery/http`
- `user_handler.go`: HTTP handlers for user endpoints
- `router.go`: Route definitions
- `middleware.go`: HTTP middleware (logging, CORS, recovery)

### `/pkg/supabase`
- `client.go`: Supabase client wrapper

## 🔧 Development

### Adding New Features

1. **Define domain entities** in `internal/domain/`
2. **Create repository interface** in the domain layer
3. **Implement repository** in `internal/repository/`
4. **Add business logic** in `internal/usecase/`
5. **Create HTTP handlers** in `internal/delivery/http/`
6. **Wire dependencies** in `cmd/api/main.go`

### Best Practices

- Keep domain layer pure (no external dependencies)
- Use interfaces for all external dependencies
- Handle errors at appropriate layers
- Validate input at the delivery layer
- Keep business logic in the usecase layer
- Use dependency injection for better testability

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 🙏 Acknowledgments

- Clean Architecture by Robert C. Martin (Uncle Bob)
- Go community for excellent tooling
- Supabase for the amazing backend platform
