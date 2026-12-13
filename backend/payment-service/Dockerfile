FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o /payment-service ./cmd/server

FROM alpine:3.20
RUN apk --no-cache add ca-certificates || true
WORKDIR /root/
COPY --from=builder /payment-service .
EXPOSE 8084
CMD ["./payment-service"]
