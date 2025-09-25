# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o employee-service ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=builder /app/employee-service /employee-service
COPY --from=builder /app/migrations /migrations
ENV PORT=8080 \
    MIGRATIONS_DIR=/migrations \
    DATABASE_URL=postgres://postgres:postgres@db:5432/employees?sslmode=disable
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/employee-service"]


