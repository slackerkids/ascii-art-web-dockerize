FROM golang:1.25.5-alpine AS builder

WORKDIR /build

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o ascii-art-web ./cmd/server

FROM alpine:latest

WORKDIR /app

COPY --from=builder /build/ascii-art-web .
COPY --from=builder /build/assets ./assets
COPY --from=builder /build/web ./web

EXPOSE 8080

CMD ["./ascii-art-web"]