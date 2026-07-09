# First API

My first backend API built with Go for the FlyRank Backend AI Engineering track.

## Endpoints

### GET /

Returns a welcome message.

Example response:

```json
{
  "message": "Hello FlyRank, I'm glad to be here!"
}
```

### GET /health

Returns the service health status.

Example response:

```json
{
  "status": "ok"
}
```

### GET /about

Returns basic information about the API.

Example response:

```json
{
  "name": "first-api",
  "version": "1.0.0"
}
```

## Run locally

```bash
go run .
```

The server will start on http://localhost:8080.