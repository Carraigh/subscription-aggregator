# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Генерируем swagger-документацию
RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    swag init -g ./cmd/app/main.go -o ./cmd/app/docs

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/app

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

# Копируем бинарник и swagger-файлы в /root/
COPY --from=builder /app/app .
COPY --from=builder /app/cmd/app/docs/swagger.json .
COPY --from=builder /app/cmd/app/docs/swagger.yaml .

EXPOSE 8080

CMD ["./app"]
