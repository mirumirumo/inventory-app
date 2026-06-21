# --- Stage 1: ビルド ---
FROM golang:1.24-bookworm AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-w -s" -o /app/server ./cmd/main.go

# --- Stage 2: デプロイ ---
FROM debian:bookworm-slim AS deploy
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates && \
    rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /app/server ./server
COPY --from=builder /app/db/migrations ./db/migrations
USER nobody
ENTRYPOINT ["/app/server"]
