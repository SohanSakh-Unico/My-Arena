# Multi-stage build to compile the Go app and produce a minimal runtime image
FROM golang:1.24-alpine AS builder
WORKDIR /app
# Cache dependencies first
COPY go.mod go.sum ./
RUN go mod download
# Copy the rest of the source
COPY . .
# Build a static Linux AMD64 binary for ECS Fargate
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64
RUN go build -o app main.go

# Use a minimal distroless image for runtime
FROM gcr.io/distroless/static-debian12
# Copy binary
COPY --from=builder /app/app /app
# Set entrypoint to the binary; command/args will be overridden by the scheduler as needed
ENTRYPOINT ["/app"]
