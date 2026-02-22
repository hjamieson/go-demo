# Centralizes the Go version so all stages stay in sync
FROM golang:1.24 AS base

WORKDIR /build
COPY go.mod .
RUN go mod download

# ---- Stage 2: Test ----
# Runs unit tests — build fails here if tests fail
FROM base AS test

COPY . .
RUN go test -v ./...

# ---- Stage 3: Builder ----
# Only runs if tests pass
FROM test AS builder

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# ---- Stage 4: Development ----
# Includes shell and debugging tools, never used in production
FROM alpine:latest AS development

RUN apk add --no-cache curl bash
COPY --from=builder /build/server /server
RUN mkdir -p /data

EXPOSE 8080
CMD ["/server"]

# ---- Stage 5: Production ----
# Minimal, hardened, no extras
FROM scratch AS production

COPY --from=builder /build/server /server

EXPOSE 8080
CMD ["/server"]
