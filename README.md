# Gin REST API — Events

A REST API built with [Gin](https://github.com/gin-gonic/gin) for creating and managing events, with user signup/login and JWT-based authentication. Data is persisted to a local SQLite database.

## Features

- User signup and login with hashed passwords (bcrypt)
- JWT authentication for protected routes
- CRUD operations for events
- Event registration / cancellation for authenticated users
- SQLite storage (via `mattn/go-sqlite3`)

## Tech Stack

- Go 1.23
- [Gin](https://github.com/gin-gonic/gin) web framework
- SQLite (`mattn/go-sqlite3`)
- [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) for tokens
- `golang.org/x/crypto/bcrypt` for password hashing

## Project Structure

```
.
├── main.go              # Entry point, starts the server on localhost:8080
├── db/                  # Database connection and table setup
├── models/              # Event and User models with DB access methods
├── routes/              # Route handlers (events, users, registration)
├── middlewares/         # Auth middleware (JWT verification)
├── utils/                # Password hashing and JWT helpers
└── apitests/             # Sample .http requests for manual testing
```

## Getting Started

### Prerequisites

- Go 1.23+

### Run locally

```bash
go run main.go
```

The server starts at `http://localhost:8080` and creates `api.db` (SQLite) in the project root on first run.

## API Endpoints

### Public

| Method | Path              | Description          |
|--------|-------------------|----------------------|
| POST   | `/signup`         | Create a new user    |
| POST   | `/login`          | Log in, returns JWT  |
| GET    | `/events`         | List all events      |
| GET    | `/events/:id`     | Get a single event   |

### Protected (requires `Authorization` header with JWT)

| Method | Path                        | Description               |
|--------|-----------------------------|----------------------------|
| POST   | `/events`                   | Create an event            |
| PUT    | `/events/:id`                | Update an event             |
| DELETE | `/events/:id`                | Delete an event             |
| POST   | `/events/:id/register`       | Register for an event       |
| DELETE | `/events/:id/register`       | Cancel event registration   |

Sample requests for each endpoint are available in the [`apitests/`](./apitests) directory (compatible with the [Http Client](https://plugins.jetbrains.com/plugin/13121-http-client) / REST Client format).

## License

No license specified.