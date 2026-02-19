FROM golang:1.25.5

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o ascii-art-web ./cmd/server

EXPOSE 8080

CMD ["./ascii-art-web"]