# Stage 1: Build binary
FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/veyora-server ./main.go

# Stage 2: Minimal runtime image
FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && mkdir -p /app/uploads

COPY --from=builder /app/veyora-server /app/veyora-server

EXPOSE 8080
CMD ["/app/veyora-server"]
