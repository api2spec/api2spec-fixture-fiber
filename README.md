# api2spec-fixture-fiber

A Fiber (Go) API fixture for testing api2spec.

## Prerequisites

- Go 1.21 or later

## Build

```bash
go build -o api2spec-fixture-fiber .
```

## Run

```bash
# Run directly
go run main.go

# Or build and run
go build -o api2spec-fixture-fiber .
./api2spec-fixture-fiber
```

The server will start on port 8080.

## API Endpoints

### Health

- `GET /health` - Health check
- `GET /health/ready` - Readiness check

### Users

- `GET /users` - List all users
- `POST /users` - Create a new user
- `GET /users/:id` - Get a user by ID
- `PUT /users/:id` - Update a user
- `DELETE /users/:id` - Delete a user
- `GET /users/:id/posts` - Get posts by a user

### Posts

- `GET /posts` - List all posts
- `POST /posts` - Create a new post
- `GET /posts/:id` - Get a post by ID
