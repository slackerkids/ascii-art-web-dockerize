.PHONY: app-run build run stop rm start clean

IMAGE_NAME=ascii-art-web
CONTAINER_NAME=ascii-art-web
PORT=8080

app-run:
	go run cmd/server/main.go

build:
	docker build -t $(IMAGE_NAME) .

run:
	docker run -d \
		--name $(CONTAINER_NAME) \
		-p $(PORT):8080 \
		$(IMAGE_NAME)

stop:
	docker stop $(CONTAINER_NAME)

rm:
	docker rm $(CONTAINER_NAME)

start: build run

clean: stop rm