# syntax=docker/dockerfile:1

# Build context: backend/  (docker build -f backend/Dockerfile backend)
# Targets: `api` (default) and `consumer`.

FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api && \
    go build -trimpath -ldflags="-s -w" -o /out/consumer ./cmd/consumer

FROM alpine:3.22 AS runtime
RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 app
USER app

FROM runtime AS consumer
COPY --from=build /out/consumer /usr/local/bin/consumer
EXPOSE 2112
ENTRYPOINT ["/usr/local/bin/consumer"]

# Last stage = default target when none is given.
FROM runtime AS api
COPY --from=build /out/api /usr/local/bin/api
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
