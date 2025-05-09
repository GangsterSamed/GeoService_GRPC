FROM golang:1.23-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /jsonrpc_server_main ./server/jsonrpc_server/main.go

FROM alpine:3.19
WORKDIR /app

COPY --from=builder /jsonrpc_server_main .
COPY .env .

EXPOSE 8081
HEALTHCHECK --interval=5s --timeout=3s CMD nc -z localhost 8081 || exit 1

CMD ["./jsonrpc_server_main"]