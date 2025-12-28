# --- build stage ---
FROM golang:1.22-alpine AS build

WORKDIR /src

RUN apk add --no-cache git

# deps
COPY go.mod go.sum ./
RUN go mod download

# source
COPY . .

# build playlist-service binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/playlist-service ./cmd/playlist-service

# install goose (migrations runner)
RUN CGO_ENABLED=0 GOOS=linux go install github.com/pressly/goose/v3/cmd/goose@latest
RUN cp /go/bin/goose /out/goose

# --- runtime stage ---
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=build /out/playlist-service /app/playlist-service
COPY --from=build /out/goose /app/goose

# migrations
COPY migrations /app/migrations

# entrypoint
COPY docker/entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

EXPOSE 8090

ENTRYPOINT ["/app/entrypoint.sh"]
