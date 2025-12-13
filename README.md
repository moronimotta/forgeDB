# Overview

ForgeDB is a CRUD Bootstrap tool for Go applications that automatically generates RESTful API endpoints based on GORM entities. Built to streamline backend development, it eliminates repetitive boilerplate code by using Go's reflection system to dynamically create database operations and HTTP routes.

The tool provides automatic CRUD (Create, Read, Update, Delete) endpoint generation for any GORM entity, flexible database connection configuration (supporting both connection strings and granular parameters), and an extensible system for adding custom endpoints alongside the generated routes.

How to use:
- Define your GORM entities as Go structs
- Configure database connection (PostgreSQL supported)
- Call `NewEndpoint()` to auto-generate full CRUD routes
- Add custom endpoints with `AddCustomEndpoint()` for specialized operations

Purpose:
- Accelerate Go API development by automating standard CRUD operations
- Practice advanced Go concepts: reflection, interfaces, and generic repository patterns
- Build reusable tools that improve developer productivity

[Software Demo Video](http://youtube.link.goes.here)

# Development Environment

Tools:
- Visual Studio Code with Go extension
- Go SDK (1.21+)
- PostgreSQL database
- Docker (optional, for containerized PostgreSQL)
- Git and GitHub

Languages and libraries:
- Go (Golang)
- GORM (ORM for database operations)
- Gin (HTTP web framework)
- gorm.io/driver/postgres (PostgreSQL driver)
- reflect package (dynamic type operations)

# Useful Websites

- https://go.dev/doc/ (Go documentation)
- https://gorm.io/docs/ (GORM ORM documentation)
- https://gin-gonic.com/docs/ (Gin web framework documentation)
- https://pkg.go.dev/reflect (Go reflect package reference)
- https://www.postgresql.org/docs/ (PostgreSQL documentation)

# Future Work

- Add support for additional databases (MySQL, SQLite, MongoDB)
- Implement middleware system for authentication/authorization on generated routes
- Generate OpenAPI/Swagger documentation automatically from entities
- Add query parameter filtering, pagination, and sorting to GET endpoints
- Create CLI tool for code generation and project scaffolding
- Implement relationship handling (one-to-many, many-to-many) in CRUD operations
- Add comprehensive unit and integration tests with test coverage reporting
- Support for soft deletes and audit logging on all CRUD operations