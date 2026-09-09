# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 app \
 && mkdir -p /media && chown app:app /media

COPY --from=build /out/api /usr/local/bin/api

USER app
WORKDIR /app
ENV MEDIA_DIR=/media
EXPOSE 8080

# Конфиг целиком из окружения: файла .env в образе нет и быть не должно.
ENTRYPOINT ["api"]
