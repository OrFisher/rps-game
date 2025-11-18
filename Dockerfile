# ----------------------------------------------------------------------
# Stage 1: Build the Go application
# Uses a Go image to compile the source code
# ----------------------------------------------------------------------
FROM golang:1.22-alpine AS builder

# Set necessary environment variables for CGO (required for static compilation on Alpine)
ENV CGO_ENABLED=0

# Set the working directory inside the container
WORKDIR /app

# Copy the Go source code (main.go)
COPY main.go .

# Build the executable binary for Linux
# -ldflags="-s -w" reduces the size of the binary by stripping debug symbols
RUN go build -ldflags="-s -w" -o rps-game main.go

# ----------------------------------------------------------------------
# Stage 2: Create the final lean image
# Uses the minimal Alpine base image for a small footprint
# ----------------------------------------------------------------------
FROM alpine:latest

# Set the working directory for the application
WORKDIR /root/

# Copy the static binary from the builder stage
COPY --from=builder /app/rps-game .

# The application is interactive (CLI), so we need to attach the terminal.
# ENTRYPOINT executes the binary when the container starts.
ENTRYPOINT ["./rps-game"]