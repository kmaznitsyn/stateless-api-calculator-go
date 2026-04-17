# Stateless API Calculator

A simple stateless REST API calculator built with Go.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Welcome message |
| POST | `/add` | Add two numbers |
| POST | `/subtract` | Subtract two numbers |
| POST | `/multiply` | Multiply two numbers |
| POST | `/divide` | Divide two numbers |
| POST | `/divide/rest` | Integer division remainder |

## Request Format

```json
{
  "a": 10,
  "b": 5
}
```

## Response Format

```json
{
  "result": 15
}
```

## Run

```bash
go run ./cmd/app/main.go
```

## Test

```bash
go test ./...
```
