# Stage 1: Build the Go application
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod .
COPY go.sum .

# Download Go modules
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the Go application
# CGO_ENABLED=0 ensures a statically linked binary (no external C dependencies)
# -o specifies the output file name
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/redis-test .

# Stage 2: Create a minimal runtime image
FROM alpine:3.19

# Install ca-certificates for HTTPS communication if needed
RUN apk add --no-cache ca-certificates

# Copy the built binary from the builder stage
COPY --from=builder /app/redis-test /usr/local/bin/redis-test

# Command to run the application when the container starts
CMD ["redis-test"]
