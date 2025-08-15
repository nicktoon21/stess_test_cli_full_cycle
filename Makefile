.PHONY: build clean docker-build test test-docker

# Variáveis
BINARY_NAME=stress_test
DOCKER_IMAGE=stress_test

# Comandos básicos
build:
	go build -o $(BINARY_NAME) .

clean:
	rm -f $(BINARY_NAME)

# Testes
test:
	./$(BINARY_NAME) --url=https://httpbin.org/get --requests=10 --concurrency=3

test-docker:
	docker run $(DOCKER_IMAGE) --url=https://httpbin.org/get --requests=10 --concurrency=3

# Docker
docker-build:
	docker build -t $(DOCKER_IMAGE) .
