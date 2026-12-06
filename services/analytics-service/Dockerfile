FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

WORKDIR /app/services/analytics-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /analytics-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /analytics-service .
EXPOSE 50051
CMD ["./analytics-service"]
