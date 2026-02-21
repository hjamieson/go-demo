# ---- Stage 1: Builder ----
# Full Go toolchain to compile our app
FROM golang:1.24 AS builder

WORKDIR /build

# Copy module files first (layer cache optimization)
COPY go.mod .

# Download dependencies (cached unless go.mod changes)
RUN go mod download

# Copy source and build
COPY main.go .

# Build a fully static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# ---- Stage 2: Final Image ----
# Completely empty base image
FROM alpine:latest
RUN mkdir -p /data

# Copy ONLY the compiled binary from the builder stage
COPY --from=builder /build/server /server

EXPOSE 8080

CMD ["/server"]
