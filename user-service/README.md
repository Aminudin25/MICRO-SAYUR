# User Service - Micro Sayur

A microservice for user management in the Micro Sayur eCommerce platform, built with Go.

## Overview

This service handles user authentication, registration, and management for the Micro Sayur application. It provides RESTful APIs for user operations including sign-in, user profiles, and role-based access control.

## Features

- User authentication with JWT tokens
- Role-based access control (Super Admin, Customer)
- User profile management with location data (latitude/longitude)
- PostgreSQL database with GORM ORM
- Redis integration
- Input validation
- Graceful server shutdown
- Health check endpoint

## Tech Stack

- **Language**: Go 1.25.3
- **Framework**: Echo v4
- **Database**: PostgreSQL with GORM
- **Cache**: Redis
- **Authentication**: JWT
- **Configuration**: Viper (with .env support)
- **CLI**: Cobra
- **Validation**: go-playground/validator
- **Logging**: Logrus

## Project Structure

```
user-service/
├── cmd/                    # CLI commands
├── config/                 # Configuration management
├── database/
│   ├── migrations/         # Database migration files
│   └── seeds/             # Database seed data
├── internal/
│   ├── adapter/
│   │   ├── handler/       # HTTP handlers
│   │   └── repository/    # Data access layer
│   ├── apps/              # Application setup
│   └── core/
│       ├── domain/        # Domain models and entities
│       └── service/       # Business logic
├── utils/                 # Utility functions
├── main.go                # Application entry point
├── go.mod                 # Go module file
└── .env                   # Environment variables
```

## Prerequisites

- Go 1.25.3 or later
- PostgreSQL
- Redis (optional, for caching)
- Git

## Installation

1. Clone the repository:
```bash
git clone https://github.com/your-username/micro-sayur.git
cd micro-sayur/user-service
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
Copy the `.env` file and update the values according to your environment:
```bash
cp .env .env.local
```

Edit `.env.local` with your database and other configurations.

## Configuration

The application uses environment variables for configuration. Key variables include:

- `APP_PORT`: Server port (default: 8080)
- `APP_ENV`: Environment (development/production)
- `DATABASE_HOST`: PostgreSQL host
- `DATABASE_PORT`: PostgreSQL port
- `DATABASE_USER`: PostgreSQL username
- `DATABASE_PASSWORD`: PostgreSQL password
- `DATABASE_NAME`: Database name
- `JWT_SECRET_KEY`: Secret key for JWT token generation
- `JWT_ISSUER`: JWT issuer

## Database Setup

1. Create a PostgreSQL database named `microsayur_user`

2. Run migrations using the CLI command:
   ```bash
   go run main.go migrate
   ```
   This will execute all SQL migration files in `database/migrations/` in order.

3. Run seeders to populate initial data:
   ```bash
   go run main.go seed
   ```
   This will create roles (Super Admin, Customer) and a default admin user.

## CLI Commands

The application provides several CLI commands:

- `start`: Start the server
- `migrate`: Run database migrations
- `seed`: Run database seeders

## Running the Application

Start the server:
```bash
go run main.go start
```

Or using the CLI:
```bash
./user-service start
```

The server will start on the configured port (default: 8080).

## API Endpoints

### Health Check
- `GET /api/check` - Health check endpoint

### Authentication
- `POST /signin` - User sign-in

Request body:
```json
{
  "email": "user@example.com",
  "password": "password"
}
```

Response:
```json
{
  "message": "success signin",
  "data": {
    "id": 1,
    "name": "User Name",
    "email": "user@example.com",
    "phone": "1234567890",
    "latitude": "-6.2088",
    "longitude": "106.8456",
    "role": "Customer",
    "access_token": "jwt_token_here"
  }
}
```

## Development

### Building

Build the application:
```bash
go build -o user-service main.go
```

### Testing

Run tests:
```bash
go test ./...
```

### Code Style

This project follows Go best practices and uses standard Go formatting. Run:
```bash
go fmt ./...
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Contact

For questions or support, please contact the development team.



migrate create -ext sql -dir db/migrations -seq create_users_table

migrate -database "postgres://postgres:postgres@localhost:5432/microsayur_user?sslmode=disable" -path database/migrations up