# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Set Go proxy for China
ENV GOPROXY=https://goproxy.cn,direct

# Install build dependencies
RUN apk add --no-cache gcc musl-dev libc-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o main .

# Runtime stage
FROM --platform=linux/amd64 alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/main .

# Expose port
EXPOSE 8080

# Volume for database persistence
VOLUME ["/app/data"]

# Environment variable for database dsn
ENV DB_DSN=sqlite:///app/data/coding-plan.db

# Run the application
CMD ["./main"]
