FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/.env .
# Jika ada folder template atau config statis lainnya, bisa dicopy juga.

EXPOSE 7500
CMD ["./main"]
