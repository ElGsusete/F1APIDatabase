# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api && \
    CGO_ENABLED=0 go build -o /ingest ./cmd/ingest

# Runtime image (API + ingest binaries for docker-compose)
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /api /api
COPY --from=builder /ingest /ingest
EXPOSE 8080
CMD ["/api"]
