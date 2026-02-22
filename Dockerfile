# ---- Stage 1: Base ----
FROM golang:1.24 AS base

WORKDIR /build

# Copy everything so go mod tidy can see imports
COPY go.mod .
COPY *.go .

# Generate go.sum, then download and verify
RUN go mod tidy && go mod download && go mod verify

# ---- Stage 2: Test ----
FROM base AS test

RUN go test -v ./...

# ---- Stage 3: Builder ----
FROM test AS builder

ARG BUILD_VERSION=dev
ARG BUILD_TIME

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-X main.Version=${BUILD_VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -o server .

# ---- Stage 4: Development ----
FROM alpine:latest AS development

RUN apk add --no-cache curl bash
RUN mkdir -p /data
COPY --from=builder /build/server /server

EXPOSE 8080
CMD ["/server"]

# ---- Stage 5: Production ----
FROM scratch AS production

COPY --from=builder /build/server /server

EXPOSE 8080
CMD ["/server"]
