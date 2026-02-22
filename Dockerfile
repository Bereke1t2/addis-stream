# 1. Builder Stage
FROM golang:1.24-alpine AS builder

# Set the environment to use the vendor folder
ENV GO111MODULE=on

WORKDIR /addis-stream

# Copy the go.mod and the vendor folder we just created
COPY go.mod go.sum ./
COPY vendor/ vendor/

# Note: We NO LONGER run 'go mod download' 
# because everything is already in /vendor

COPY . .

# Build using the vendor folder (-mod=vendor is the key)
RUN go build -mod=vendor -o main ./cmd/server/main.go

# 2. Final Stage (Small Image)
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /addis-stream/main .

EXPOSE 9090
CMD ["./main"]