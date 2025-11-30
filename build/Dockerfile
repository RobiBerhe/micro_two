FROM golang:1.23.12-alpine AS builder

WORKDIR /workspace

# Install build tools if necessary (e.g. git)
# RUN apk add --no-cache git

# Copy go.work and go.mod files first for caching
COPY go.work .
COPY go.work.sum .
COPY api/go.mod api/go.mod
COPY api/go.sum api/go.sum
COPY pkg/go.mod pkg/go.mod
COPY pkg/go.sum pkg/go.sum
COPY services/user/go.mod services/user/go.mod
COPY services/user/go.sum services/user/go.sum
COPY services/product/go.mod services/product/go.mod
COPY services/product/go.sum services/product/go.sum
COPY services/order/go.mod services/order/go.mod
COPY services/order/go.sum services/order/go.sum
COPY services/gateway/go.mod services/gateway/go.mod
COPY services/gateway/go.sum services/gateway/go.sum

# Download dependencies
RUN go mod download

# Copy source code
COPY api api
COPY pkg pkg
COPY services services

# Build the specific service
ARG SERVICE_NAME
RUN go build -o /app/server ./services/${SERVICE_NAME}/cmd/main.go

# Final stage
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .

# Expose ports (documentation only, docker-compose handles mapping)
EXPOSE 8080 50051 50052 50053

CMD ["./server"]
