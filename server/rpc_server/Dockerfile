FROM golang:1.23-alpine AS builder

WORKDIR /app

# Копируем зависимости первыми для кэширования
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY .. .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o /rpc_server_main ./server/rpc_server/main.go

# Stage 2: Runtime
FROM alpine:3.19

WORKDIR /app

# Копируем бинарник и миграции
COPY --from=builder /rpc_server_main .
COPY .env .

EXPOSE 1234

HEALTHCHECK --interval=5s --timeout=3s CMD nc -z localhost 1234 || exit 1

CMD ["./rpc_server_main"]