# =========================
# STAGE 1: BUILD
# =========================
FROM golang:1.24.0-alpine AS builder

WORKDIR /app

# Install git (dibutuhkan untuk beberapa go modules)
RUN apk add --no-cache git

# Copy go module files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/server

# =========================
# STAGE 2: RUNTIME
# =========================
FROM alpine:3.19

WORKDIR /app

# Install CA certificates (penting untuk HTTPS/JWT di future)
RUN apk add --no-cache ca-certificates

# Copy binary from builder
COPY --from=builder /app/app .

# Copy env file
COPY .env .

EXPOSE 8080

CMD ["./app"]
