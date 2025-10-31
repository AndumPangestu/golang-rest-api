# Golang REST API - User Management

REST API yang dibangun dengan Golang menggunakan Gin Framework, GORM, dan Viper untuk configuration management.

## Features

- ✅ User Registration & Authentication (JWT)
- ✅ CRUD Operations untuk User
- ✅ Role-based Access Control (User & Admin)
- ✅ Password Hashing dengan Bcrypt
- ✅ Input Validation
- ✅ Clean Architecture
- ✅ Configuration Management dengan Viper
- ✅ Database Migration dengan GORM
- ✅ Middleware (Auth, Logger, CORS)
- ✅ Standardized API Response

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **Config**: Viper
- **Auth**: JWT (golang-jwt/jwt)
- **Validation**: go-playground/validator

## Project Structure

```
golang-rest-api/
├── cmd/api/              # Application entry point
├── internal/             # Private application code
│   ├── config/          # Configuration
│   ├── domain/          # Domain entities
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # Middlewares
│   └── dto/             # Data Transfer Objects
├── pkg/                 # Public libraries
│   ├── database/        # Database connection
│   ├── response/        # API response helpers
│   └── utils/           # Utilities (hash, jwt)
└── config/              # Configuration files
```

## Setup Instructions

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Git

### Installation

1. **Clone repository**

```bash
git clone https://github.com/andumpangestu/golang-rest-api.git
cd golang-rest-api
```

2. **Install dependencies**

```bash
go mod download
```

3. **Setup Database**

```bash
# Login ke PostgreSQL
psql -U postgres

# Buat database
CREATE DATABASE golang_rest_api;
```

4. **Setup Environment**

```bash
# Copy file .env.example
cp .env.example .env

# Edit .env sesuai konfigurasi Anda
nano .env
```

Isi file `.env`:

```env
SERVER_PORT=8080
SERVER_ENV=development

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=golang_rest_api
DB_SSLMODE=disable

JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_EXPIRE_HOUR=24
```

5. **Run Application**

```bash
# Development mode
go run cmd/api/main.go

# Build & Run
go build -o bin/api cmd/api/main.go
./bin/api
```

Server akan berjalan di `http://localhost:8080`

## API Endpoints

### Authentication

#### Register

```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

#### Login

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}
```

Response:

```json
{
  "status": "success",
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "role": "user",
      "is_active": true
    }
  }
}
```

### Users (Protected Routes)

Semua endpoint berikut membutuhkan header Authorization:

```
Authorization: Bearer <your_jwt_token>
```

#### Get Profile

```http
GET /api/v1/users/profile
```

#### Update Profile

```http
PUT /api/v1/users/:id
Content-Type: application/json

{
  "name": "John Updated",
  "email": "john.updated@example.com"
}
```

#### Change Password

```http
POST /api/v1/users/change-password
Content-Type: application/json

{
  "old_password": "password123",
  "new_password": "newpassword123"
}
```

### Admin Only Routes

#### Get All Users

```http
GET /api/v1/users
```

#### Get User by ID

```http
GET /api/v1/users/:id
```

#### Delete User

```http
DELETE /api/v1/users/:id
```

## Testing with cURL

### Register User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Get Profile (dengan token)

```bash
curl -X GET http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Testing with Postman

1. Import collection dari `docs/postman_collection.json`
2. Set environment variable `base_url` = `http://localhost:8080`
3. Setelah login, token akan otomatis tersimpan dan digunakan untuk request berikutnya

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(20) DEFAULT 'user',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

## Error Handling

API menggunakan standardized error response:

```json
{
  "status": "error",
  "message": "Error message",
  "error": "Detailed error information"
}
```

HTTP Status Codes:

- `200` - Success
- `201` - Created
- `400` - Bad Request / Validation Error
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `500` - Internal Server Error

## Development

### Run with Hot Reload

```bash
# Install Air
go install github.com/cosmtrek/air@latest

# Run
air
```

### Run Tests

```bash
go test ./...
```

### Code Formatting

```bash
go fmt ./...
```

## Production Deployment

1. **Build binary**

```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/api cmd/api/main.go
```

2. **Set production environment**

```bash
export SERVER_ENV=production
export JWT_SECRET=your-strong-secret-key
```

3. **Run with process manager (PM2/Systemd)**

## Security Best Practices

- ✅ Password di-hash dengan bcrypt
- ✅ JWT untuk authentication
- ✅ Input validation
- ✅ SQL injection protection (GORM)
- ✅ CORS configuration
- ⚠️ Pastikan ganti `JWT_SECRET` di production
- ⚠️ Gunakan HTTPS di production
- ⚠️ Implement rate limiting untuk production

## TODO / Future Improvements

- [ ] Unit & Integration Tests
- [ ] API Documentation dengan Swagger
- [ ] Logging dengan structured logger (logrus/zap)
- [ ] Rate Limiting
- [ ] Email verification
- [ ] Forgot Password
- [ ] Refresh Token
- [ ] Docker & Docker Compose
- [ ] CI/CD Pipeline
- [ ] Monitoring & Metrics

## Contributing

1. Fork repository
2. Create feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to branch (`git push origin feature/AmazingFeature`)
5. Open Pull Request

## License

This project is licensed under the MIT License.

## Contact

Your Name - [@yourtwitter](https://twitter.com/yourtwitter)

Project Link: [https://github.com/andumpangestu/golang-rest-api](https://github.com/andumpangestu/golang-rest-api)
