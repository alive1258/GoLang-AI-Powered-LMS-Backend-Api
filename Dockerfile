FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM alpine:3.19
RUN adduser -D appuser
WORKDIR /app
COPY --from=builder /bin/api /app/api
USER appuser
EXPOSE 8080
ENTRYPOINT ["/app/api"]