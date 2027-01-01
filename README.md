# REST API (Go)

A REST API for creating events, authenticating users, and registering users for events. It is built with Go, Gin, SQLite, bcrypt, and JWT.

## Features

- User signup and login
- Password hashing with bcrypt
- JWT authentication with two-hour expiration
- Create, read, update, and delete events
- Register for and cancel event registrations
- SQLite database created automatically on startup
- VS Code REST Client examples in `api-test/`

## Tech Stack

- Go
- Gin web framework
- SQLite with `go-sqlite3`
- JWT with `golang-jwt/jwt`
- bcrypt with `golang.org/x/crypto`

## Requirements

- Go 1.27 or later
- A C compiler for the SQLite driver (`go-sqlite3` uses CGO)
- `gcc` or another C compiler available on your system

On Fedora, install the compiler with:

```bash
sudo dnf install gcc
```

## Project Structure

```text
.
├── main.go                 # Application entry point
├── db/
│   └── db.go               # SQLite connection and table creation
├── middleware/
│   └── auth.go             # JWT authentication middleware
├── models/
│   ├── user.go             # User persistence and credential validation
│   └── event.go            # Event and registration model operations
├── routes/
│   ├── routes.go           # Route registration
│   ├── users.go            # Signup and login handlers
│   ├── events.go           # Event handlers
│   └── register.go         # Event registration handlers
├── utils/
│   ├── jwt.go              # JWT generation and validation
│   └── hash.go             # bcrypt password helpers
├── api-test/               # VS Code REST Client request examples
├── api.db                  # SQLite database created/used by the app
├── go.mod
└── go.sum
```

## Setup

Clone or download the project, then enter the project directory:

```bash
cd REST-API\(go\)
```

Download dependencies:

```bash
go mod download
```

Start the server:

```bash
go run .
```

The API listens on:

```text
http://localhost:8080
```

On startup, the application opens `api.db` in the current working directory and creates the required tables if they do not exist.

If port 8080 is already in use, stop the existing server before running `go run .` again. Check the listener with:

```bash
ss -lntp | grep ':8080'
```

## Database

The application uses SQLite and stores data in `api.db`.

### Users

```text
users
  id        INTEGER PRIMARY KEY AUTOINCREMENT
  email     TEXT NOT NULL UNIQUE
  password  TEXT NOT NULL
```

Passwords are stored as bcrypt hashes.

### Events

```text
events
  id          INTEGER PRIMARY KEY AUTOINCREMENT
  name        TEXT NOT NULL
  description TEXT
  date_time   DATETIME NOT NULL
  location    TEXT NOT NULL
  user_id     INTEGER NOT NULL
```

### Registrations

```text
registrations
  id       INTEGER PRIMARY KEY AUTOINCREMENT
  event_id INTEGER NOT NULL
  user_id  INTEGER NOT NULL
```

The database schema has foreign keys for event/user relationships, but SQLite foreign-key enforcement is not explicitly enabled by this application.

## Authentication

Authentication uses JWTs signed with HS256.

1. Create a user with `POST /signup`.
2. Log in with `POST /login`.
3. Copy the returned `token`.
4. Send it in the `Authorization` header for protected routes:

```http
Authorization: <jwt-token>
```

The token expires after two hours.

The JWT secret is currently hardcoded in `utils/jwt.go`. For a production application, move it to an environment variable or secret manager.

## API Endpoints

Base URL:

```text
http://localhost:8080
```

### Public Routes

| Method | Endpoint | Description |
|---|---|---|
| POST | `/signup` | Create a user |
| POST | `/login` | Authenticate and receive a JWT |
| GET | `/events` | Get all events |
| GET | `/events/:id` | Get one event |

### Protected Routes

Send the JWT in the `Authorization` header.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/events` | Create an event |
| PUT | `/events/:id` | Update an event owned by the authenticated user |
| DELETE | `/events/:id` | Delete an event |
| POST | `/events/:id/register` | Register the authenticated user for an event |
| DELETE | `/events/:id/register` | Cancel the authenticated user's registration |

`DELETE /events/:id` is protected by authentication, but the current handler does not verify that the authenticated user owns the event.

## Request Examples

### Signup

```http
POST http://localhost:8080/signup
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "test"
}
```

### Login

```http
POST http://localhost:8080/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "test"
}
```

Example response:

```json
{
  "message": "login succesful",
  "token": "<jwt-token>"
}
```

### Create an Event

```http
POST http://localhost:8080/events
Content-Type: application/json
Authorization: <jwt-token>

{
  "name": "Test Event",
  "DateTime": "2024-07-01T10:00:00Z",
  "location": "Location",
  "description": "This is a sample event."
}
```

Use `DateTime` for the event date/time. The Go `time.Time` field expects an RFC3339 timestamp.

### Get Events

```http
GET http://localhost:8080/events
```

### Update an Event

```http
PUT http://localhost:8080/events/1
Content-Type: application/json
Authorization: <jwt-token>

{
  "name": "Updated Event",
  "description": "Updated description",
  "location": "Updated location",
  "DateTime": "2024-07-01T10:00:00Z"
}
```

### Register for an Event

```http
POST http://localhost:8080/events/1/register
Authorization: <jwt-token>
```

### Cancel Registration

```http
DELETE http://localhost:8080/events/1/register
Authorization: <jwt-token>
```

## JSON Field Names

The event model currently has no JSON tags, so Go's default JSON field names are used:

- `Id`
- `Name`
- `Description`
- `DateTime`
- `Location`
- `UserId`

The request binder accepts `DateTime` for the event date/time. The earlier `date` field name is ignored because it does not map to the model field.

The user model also uses Go's default field names for JSON binding:

- `ID`
- `Email`
- `Password`

JSON binding is case-insensitive for matching field names, but using the names above is safest.

## REST Client Examples

The `api-test/` directory contains `.http` files for VS Code's REST Client extension:

- `create-user.http`
- `login.http`
- `get-event.http`
- `get-single-event.http`
- `create-event.http`
- `update-event.http`
- `delete-event.http`
- `register.http`
- `cancel-registration.http`

The reusable `.http` files use `@token = your-jwt-token` and `Authorization: {{token}}`.
Run `POST /login`, replace the `@token` value with a fresh token, and then send the protected request.

For personal requests containing fresh tokens, use a file ending in `.local.http` or place it in `api-test/local/`. These paths are ignored by Git.

`delete-event.http` currently contains a `GET /events/1` request, not a DELETE request. Use:

```http
DELETE http://localhost:8080/events/1
Authorization: <jwt-token>
```

to delete an event.

## Running Tests

No automated test suite is currently included. Build the project with:

```bash
go build .
```

Run the server and test endpoints with the `.http` files or `curl`.

## Known Limitations

- JWT secret is hardcoded.
- No environment-based configuration for port, database path, or JWT secret.
- No automated tests.
- SQLite foreign-key enforcement is not explicitly enabled.
- Event delete currently does not enforce event ownership.
- Registration delete removes rows matching event ID and user ID.
- `HashPassword` silently returns an empty string if bcrypt hashing fails.
- `server.Run(":8080")` errors are ignored in `main.go`.
- The API is intended for local development and is not production-hardened.
