# syntax=docker/dockerfile:1

# Build context: backend/  (docker build -f backend/Dockerfile backend)
# Targets: `api` (default) and `worker`.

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
    go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

FROM alpine:3.22 AS runtime
RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 app && \
    mkdir -p /data/stadiums && chown app /data/stadiums
USER app

FROM runtime AS worker
COPY --from=build /out/worker /usr/local/bin/worker
EXPOSE 2112
ENTRYPOINT ["/usr/local/bin/worker"]

# Last stage = default target when none is given.
FROM runtime AS api
COPY --from=build /out/api /usr/local/bin/api
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
