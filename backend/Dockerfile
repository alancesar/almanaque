# syntax=docker/dockerfile:1

# Build context: backend/  (docker build -f backend/Dockerfile backend)
# One image with both binaries. The default command runs the API; the worker
# is the same image with `command: ["worker"]`.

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

FROM alpine:3.25 AS runtime
# The photo directories exist (owned by `app`) so a fresh named volume mounted
# on them inherits that owner: the worker writes there, the API reads.
RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 app && \
    mkdir -p /data/stadiums /data/players && chown app /data/stadiums /data/players
USER app

COPY --from=build /out/api /usr/local/bin/api
COPY --from=build /out/worker /usr/local/bin/worker
EXPOSE 8080 2112
CMD ["api"]
