FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

WORKDIR /app/services/data-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /data-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /data-service .
EXPOSE 8080
CMD ["./data-service"]
