FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /bin/app ./cmd/api

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /bin/app .

COPY --from=builder /app/migrations ./migrations

COPY docs/ ./docs/


CMD ["./app"]