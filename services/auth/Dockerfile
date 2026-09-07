FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN go build -o auth_service .

FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/auth_service .

EXPOSE 8080

CMD ["./auth_service"]
