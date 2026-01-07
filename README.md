# SocialGo

A social media web service built with Go and Gin framework.

## Project Structure

```
SocialGo/
├── cmd/
│   └── api/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/              # Configuration
│   ├── handler/             # HTTP handlers
│   ├── middleware/          # Middleware
│   ├── model/               # Data models
│   ├── repository/          # Data access layer
│   ├── router/              # Routes
│   └── service/             # Business logic
├── pkg/
│   ├── logger/              # Logging utilities
│   └── utils/               # Common utilities
├── go.mod
├── go.sum
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- MySQL 8.0 or higher
- Redis 6.0 or higher

### Installation

1. Clone the repository
2. Copy `internal/config/config.yaml.example` to `internal/config/config.yaml`
3. Update the configuration with your database and Redis settings
4. Install dependencies:
   ```bash
   go mod download
   ```
5. Run the application:
   ```bash
   go run cmd/api/main.go
   ```

### API Endpoints

- Health check: `GET /health`
- User registration: `POST /api/v1/users/register`
- User login: `POST /api/v1/users/login`
- Get profile: `GET /api/v1/users/profile` (requires auth)
- List posts: `GET /api/v1/posts` (requires auth)
- Create post: `POST /api/v1/posts` (requires auth)
- Get post: `GET /api/v1/posts/:id` (requires auth)
- Update post: `PUT /api/v1/posts/:id` (requires auth)
- Delete post: `DELETE /api/v1/posts/:id` (requires auth)

## License

MIT License
