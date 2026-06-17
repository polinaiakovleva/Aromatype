FROM golang:1.25-alpine AS builder

ENV GOPROXY=https://goproxy.io,direct

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o server ./cmd/api

# ---- runtime ----
FROM alpine:3.21

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder /app/server .
COPY migrations/ migrations/

USER app

EXPOSE 8080

CMD ["./server"]
