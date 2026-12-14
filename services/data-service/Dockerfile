FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /data-service ./cmd/app/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /data-service .
COPY --from=builder /app/internal/pb/swagger /app/internal/pb/swagger
ENV SWAGGER_PATH=/app/internal/pb/swagger/swagger.json
EXPOSE 8080
CMD ["./data-service"]
