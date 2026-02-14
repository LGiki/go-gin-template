# Go Gin Template

A production-ready Go templated project based on the [Gin](https://github.com/gin-gonic/gin) framework. This template includes a set of common libraries and features to help you kickstart your web application development.

## Features

- **Web Framework**: [Gin](https://github.com/gin-gonic/gin) - A high-performance HTTP web framework.
- **ORM**: [GORM](https://gorm.io/) - The fantastic ORM library for Golang, with PostgreSQL support.
- **Authentication**: JWT authentication using [gin-jwt](https://github.com/appleboy/gin-jwt).
- **Configuration**: Managed by [Koanf](https://github.com/knadh/koanf) for flexible configuration loading (TOML).
- **Documentation**: API documentation auto-generated with [Swagger](https://github.com/swaggo/swag).
- **Logging**: Structured logging using Go's standard `log/slog`.
- **CORS**: Configured Cross-Origin Resource Sharing.

## Prerequisites

- **Go**: Version 1.25+ recommended.
- **OpenSSL**: Required for generating JWT keys.
- **PostgreSQL**: Database for the application.

## Getting Started

### 1. Installation

Clone the repository and download dependencies:

```bash
git clone https://github.com/lgiki/go-gin-template.git
cd go-gin-template
go mod download
```

### 2. Configuration

Copy the example configuration file to creating your local configuration:

```bash
cp config/config.template.toml config/dev.toml
```

Edit `config/dev.toml` to match your environment, specifically the `DatabaseDSN`.

### 3. Generate JWT Keys

The application uses RSA keys for JWT authentication. You can generate them using the provided script:

```bash
sh scripts/make-keys.sh
```

This will create a `keys` directory containing `private.pem` and `public.pem`.

### 4. Running the Application

To run the server in development mode:

```bash
go run cmd/server/app.go
```

The server will start on port `8000` by default (configurable in `config.toml`).

## API Documentation (Swagger)

This project integrates Swagger for API documentation.

### Accessing Documentation

When the application is running in **debug** mode (default in `config.template.toml`), you can access the Swagger UI at:

[http://localhost:8000/swagger/index.html](http://localhost:8000/swagger/index.html)

### Generating & Updating Docs

If you modify the API or add new endpoints, you need to regenerate the Swagger documentation.

1.  **Install Swag CLI**:

    ```bash
    go install github.com/swaggo/swag/cmd/swag@latest
    ```

2.  **Generate Documentation**:

    Run the following command from the project root:

    ```bash
    swag init -g cmd/server/app.go
    ```

    This command parses annotations in `cmd/server/app.go` and your controllers to update `docs/swagger.json` and `docs/docs.go`.
