FROM golang:alpine3.23

WORKDIR /app

COPY . .

RUN go mod tidy

CMD [ "go run", "./cmd/server/main.go"]