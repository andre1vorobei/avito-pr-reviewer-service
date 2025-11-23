.PHONY: build run docker-up docker-down

build:
	go build -o main ./cmd/app

run:
	go run ./cmd/app

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

