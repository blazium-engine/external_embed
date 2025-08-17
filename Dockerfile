# Multi-stage Dockerfile for building and testing external_embed
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    git \
    make \
    bash

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the applications for Linux
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/external_embed_linux ./cmd/pack
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/benchmark_linux ./cmd/benchmark

# Build tests (create test binary for main package only)
RUN go test -c -o bin/external_embed_test ./cmd/pack

# Runtime stage
FROM alpine:latest AS runtime

# Install runtime dependencies
RUN apk add --no-cache \
    bash \
    ca-certificates

# Create non-root user
RUN addgroup -g 1000 appuser && \
    adduser -D -s /bin/bash -u 1000 -G appuser appuser

# Set working directory
WORKDIR /app

# Copy binaries from builder stage
COPY --from=builder /app/bin/ /app/bin/

# Copy source code for testing
COPY --from=builder /app/ /app/

# Change ownership to appuser
RUN chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Set environment variables
ENV PATH="/app/bin:${PATH}"

# Default command
CMD ["/bin/bash"]
