FROM golang:1.24-alpine AS builder

workdir /addis-stream

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/server/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /addis-stream/main .


EXPOSE 9090

CMD ["./main"]