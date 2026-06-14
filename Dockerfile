FROM golang:1.25-alpine AS builder

ENV GOPROXY=https://goproxy.io,direct

RUN apk add --no-cache git

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o server ./cmd/api

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/server .
COPY migrations/ migrations/

EXPOSE 8080
CMD ["./server"]
