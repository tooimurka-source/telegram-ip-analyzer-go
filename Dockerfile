# Етап 1: збірка Go-застосунку
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/bot .

# Етап 2: мінімальний образ для запуску
FROM alpine:3.21

RUN apk add --no-cache ca-certificates && adduser -D -H botuser

WORKDIR /app
COPY --from=builder /app/bot /app/bot

USER botuser

ENTRYPOINT ["/app/bot"]
