# Stage 1: Build the Go application
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the binary statically, making it independent of system libraries
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/server ./cmd/server/main.go

# Stage 2: Create the final, minimal image
FROM scratch

# Copy the static assets (HTML/JS)
COPY --from=builder /app/static /static

# Copy the compiled binary
COPY --from=builder /bin/server /server

# Expose the port the server will listen on
EXPOSE 8080

# Set the entrypoint for the container
ENTRYPOINT ["/server"]