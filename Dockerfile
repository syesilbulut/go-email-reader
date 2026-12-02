# Stage 1: Build the Go application
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum to download dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire source code
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Build the application
# CGO_ENABLED=0 ensures a statically linked binary for maximum portability
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /email-reader ./cmd/email-reader/

# Stage 2: Create the final, lean runtime image
FROM alpine:latest

WORKDIR /app

# Copy the built binary from the builder stage
COPY --from=builder /email-reader /app/email-reader

# Set the working directory for file archiving
VOLUME /app/archives

# Define the entry point
CMD ["/app/email-reader"]