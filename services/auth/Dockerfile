FROM golang:1.24.0-alpine AS builder

WORKDIR /app

# Install dependancies
COPY go.mod go.sum ./
RUN go mod download

# Build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o auth-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/auth-service .

EXPOSE 8080
CMD ["./auth-service"]
