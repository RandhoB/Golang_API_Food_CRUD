# 🍔 Food Ordering API (Golang)

A practical implementation of a Food Ordering RESTful API built with **Go (Golang)** following **Clean Architecture** principles. This project features user authentication with JWT, food management, and order processing.

---

## 🏗️ Architecture & Project Structure

This project follows **Clean Architecture** to ensure separation of concerns, maintainability, and testability.

### Folder Structure
-   `config/`: Handles environment variables and application configuration.
-   `delivery/http/`: The entry point for external requests (Handlers). Uses the Gin framework.
-   `domain/`: Contains core business entities and interface contracts (The "Heart" of the app).
-   `usecase/`: Implements specific business logic and coordinates data flow between domain and repository.
-   `repository/`: Handles data persistence (PostgreSQL with GORM) and external database communication.
-   `middleware/`: Security and cross-cutting concerns like JWT authentication.
-   `tests/`: Comprehensive unit testing suite using SQLite in-memory.

---

## 🛠️ Technology Stack

-   **Language**: Go 1.25+
-   **Framework**: [Gin Gonic](https://github.com/gin-gonic/gin) (HTTP Web Framework)
-   **ORM**: [GORM](https://gorm.io/) (Object Relational Mapper)
-   **Database**: PostgreSQL
-   **Logging**: `log/slog` (Structured Logging)
-   **Containerization**: Docker (Multi-stage build)

### Key Libraries
-   `github.com/golang-jwt/jwt/v5`: For JWT token-based authentication.
-   `golang.org/x/crypto/bcrypt`: For secure password hashing.
-   `github.com/joho/godotenv`: For loading configurations from `.env`.
-   `github.com/stretchr/testify`: For simplified assertions in unit testing.

---

## 🗄️ Database Schema

The database consists of three main tables, automatically migrated by the application:

1.  **Users**
    - `id`: Primary Key
    - `name`: User's full name (max 100)
    - `email`: Unique email (max 100)
    - `password`: Hashed password (max 100)
2.  **Foods**
    - `id`: Primary Key
    - `name`: Name of the food (max 100)
    - `description`: Detailed description (max 255)
    - `price`: Floating point price (gt 0)
3.  **Orders**
    - `id`: Primary Key
    - `user_id`: Foreign Key pointing to Users
    - `total_price`: Calculated total (Quantity * Food Price)
    - `status`: Order status (default: "pending")

---

## 🚀 Getting Started

### 1. Prerequisites
- [Go](https://go.dev/dl/) installed on your machine.
- [PostgreSQL](https://www.postgresql.org/) database or [Docker](https://www.docker.com/).

### 2. Setup Project
Clone the repository and install dependencies:
```bash
go mod tidy
```

### 3. Configuration
Create a `.env` file in the root directory:
```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=food_api
JWT_SECRET=yoursecretkey
```

### 4. Run Application
Run natively:
```bash
go run main.go
```
Or use Docker:
```bash
docker build -t food-api .
docker run -p 8080:8080 --env-file .env food-api
```

### 5. Run Tests
Run the comprehensive unit test suite:
```bash
go test ./tests/... -v
```

---

## 🛣️ API Endpoints

### Authentication
-   `POST /api/v1/register`: Register a new user.
-   `POST /api/v1/login`: Login to receive a JWT token.

### Foods
-   `GET /api/v1/foods`: List all menu items (Supports `?page=X&limit=Y`).
-   `GET /api/v1/foods/:id`: Get details of a single food.
-   `POST /api/v1/foods`: Create a new food (Admin/Authorized).
-   `PUT /api/v1/foods/:id`: Update existing food (Admin/Authorized).
-   `DELETE /api/v1/foods/:id`: Delete a food (Admin/Authorized).

### Orders
-   `POST /api/v1/orders`: Create a new order (Authorized).
-   `GET /api/v1/orders`: View current user's order history (Authorized).
-   `PUT /api/v1/orders/:id/status`: Update order status (Authorized).

---

## 🛡️ Security Features
-   **Password Protection**: All passwords stored are salted and hashed using Bcrypt.
-   **JWT Protected Routes**: Sensitive operations like placing orders and managing menu items require a valid Bearer token.
-   **Graceful Shutdown**: The server handles termination signals to ensure no data is lost during shutdown.
-   **Input Validation**: Strict constraints on input string lengths and field formats.
