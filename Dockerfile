# -------- Build stage --------
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install CA certs (needed for HTTPS calls if any)
RUN apk add --no-cache ca-certificates

# Copy go mod files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o app

# -------- Runtime stage --------
FROM gcr.io/distroless/base-debian12

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/app /app/app

# Expose app port
EXPOSE 8081

# Run as non-root (distroless default)
USER nonroot:nonroot

ENTRYPOINT ["/app/app"]
