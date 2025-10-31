# Build stage
FROM golang:1.24-bullseye AS builder

RUN apt-get update && apt-get install -y git ca-certificates tzdata build-essential libolm-dev
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main cmd/main.go

# Final stage
FROM debian:bullseye-slim

RUN apt-get update && apt-get install -y ca-certificates tzdata libolm3
WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .
COPY --from=builder /app/.env .

# Expose port
EXPOSE 8086

# Run the binary
CMD ["./main"]
