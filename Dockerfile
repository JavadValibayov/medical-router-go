# Build Stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o medical-router main.go

# Run Stage (Tiny Image)
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/medical-router .
CMD ["./medical-router"]