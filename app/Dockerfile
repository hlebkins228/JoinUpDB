FROM golang:1.25.5-bookworm AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server \
    && CGO_ENABLED=0 go build -o /out/migrate ./cmd/migrations

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=build /out/server /out/migrate ./
COPY config.docker.yaml config.yaml
CMD ["sh", "-ec", "export JWT_SECRET=\"${JWT_SECRET:-$(cat /proc/sys/kernel/random/uuid)}\"; exec ./server"]
