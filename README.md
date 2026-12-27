# Go MongoDB CRUD REST API

A small REST API using Go, `gorilla/mux`, and MongoDB. It manages a `users` collection.

> This sample uses MongoDB, not PostgreSQL.

## Requirements

- Go 1.23+
- Docker with Docker Compose (or a MongoDB server)

## Run MongoDB

```bash
docker compose up -d
```

## Run the API

```bash
cp .env.example .env
go mod tidy
go run .
```

The API listens on `http://localhost:8080` by default. Environment variables can override the MongoDB URI, database, and port.

## User document

```json
{
  "id": "MongoDB ObjectID represented as a hex string",
  "username": "alice",
  "email": "alice@example.com",
  "phone": "+1-555-0100",
  "dateOfBirth": "1995-04-12T00:00:00Z"
}
```

`dateOfBirth` is encoded as an RFC3339 timestamp. MongoDB stores `id` as `_id` (ObjectID).

## Endpoints

| Method | Path | Handler | Success |
|---|---|---|---|
| GET | `/users` | GetAll | 200 |
| GET | `/users/{id}` | GetByID | 200 |
| POST | `/users` | Insert | 201 |
| PUT | `/users/{id}` | Update | 200 |
| DELETE | `/users/{id}` | Delete | 204 |

Invalid IDs and request bodies return 400. Missing users return 404.

## Examples

Create a user:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "email": "alice@example.com",
    "phone": "+1-555-0100",
    "dateOfBirth": "1995-04-12T00:00:00Z"
  }'
```

List users:

```bash
curl http://localhost:8080/users
```

Get one user (replace `USER_ID` with the returned `id`):

```bash
curl http://localhost:8080/users/USER_ID
```

Update a user:

```bash
curl -X PUT http://localhost:8080/users/USER_ID \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice-updated",
    "email": "alice@example.com",
    "phone": "+1-555-0199",
    "dateOfBirth": "1995-04-12T00:00:00Z"
  }'
```

Delete a user:

```bash
curl -X DELETE http://localhost:8080/users/USER_ID
```

## Project structure

```text
go-mongo-crud/
├── db/
│   └── mongo.go
├── handlers/
│   └── user_handler.go
├── models/
│   └── user.go
├── .env.example
├── .gitignore
├── docker-compose.yml
├── go.mod
├── main.go
└── README.md
```
