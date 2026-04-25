# --- Build stage ---
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o server ./main.go

# --- Runtime stage ---
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/frontend ./frontend

EXPOSE 3000

CMD ["./server"]