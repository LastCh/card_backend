# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git

COPY go.mod go.sum* ./
ENV GOPROXY=direct
ENV GOSUMDB=off
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server

FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache nginx sqlite ca-certificates

COPY --from=builder /out/server /app/server
COPY migrations /app/migrations
COPY docs /app/docs
COPY build/nginx/nginx.conf /etc/nginx/nginx.conf
COPY build/certs /etc/nginx/certs
COPY scripts/start.sh /start.sh

RUN chmod +x /start.sh \
    && mkdir -p /run/nginx /var/lib/nginx /var/log/nginx /app/data

EXPOSE 8888
CMD ["/start.sh"]
