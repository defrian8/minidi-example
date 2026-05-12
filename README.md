# minidi-example

A simple example project demonstrating the use of [`minidi`](https://github.com/defrian8/minidi) for dependency injection in a Go application. This project implements a basic REST API for managing assets, utilizing the Gin web framework and an SQLite database.

## Features

- Dependency Injection with `minidi`
- RESTful API built with `gin-gonic/gin`
- SQLite database integration with `mattn/go-sqlite3`
- Clean architecture layout (Handlers, Services, Repositories, Infrastructure)

## Prerequisites

- Go 1.25.0 or later

## Getting Started

1. Clone the repository and navigate into the project directory.

2. Download the required dependencies:
   ```sh
   go mod tidy
   ```

3. Run the application:
   ```sh
   go run cmd/server/main.go
   ```

## Project Structure

- `cmd/`: Application entry point.
- `internal/`:
  - `handler/`: API request handlers (Gin routes).
  - `service/`: Core business logic.
  - `repository/`: Data access layer for communicating with the database.
  - `infrastucture/`: Infrastructure components (like SQLite setup).
- `test-api/`: Contains HTTP files for testing the API endpoints.

## Dependencies

- [minidi](https://github.com/defrian8/minidi)
- [gin-gonic](https://github.com/gin-gonic/gin)
- [go-sqlite3](https://github.com/mattn/go-sqlite3)
- [google/uuid](https://github.com/google/uuid)
