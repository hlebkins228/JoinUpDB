FROM golang:1.25.5-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/server ./cmd/migrations

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /out/ ./
COPY config.docker.yaml config.yaml
CMD ["sh", "-ec", "./migrations up; export JWT_SECRET=\"${JWT_SECRET:-$(cat /proc/sys/kernel/random/uuid)}\"; POSTGRES_USER=joinup_user POSTGRES_PASSWORD=user exec ./server"]
