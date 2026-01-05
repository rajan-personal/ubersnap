.PHONY: help build up down logs test clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Docker images
	docker-compose build

up: ## Start the application
	docker-compose up --build

down: ## Stop the application
	docker-compose down

logs: ## View application logs
	docker-compose logs -f app

test: ## Run the test script
	./test.sh

clean: ## Clean up containers and volumes
	docker-compose down -v
	rm -f coupon-system

run-local: ## Run locally without Docker
	go run main.go

install-deps: ## Install Go dependencies
	go mod download
