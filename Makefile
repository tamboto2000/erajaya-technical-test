.PHONY: build

# Variables
COMPOSE_FILE := docker-compose.yaml
DOCKER_COMPOSE := $(shell which docker-compose 2>/dev/null)
ifeq ($(DOCKER_COMPOSE),)
	DOCKER_COMPOSE := docker compose
endif

# Load version from .env if exists, otherwise use default
ifneq (,$(wildcard .env))
    include .env
    export
endif

# Colors for output
COLOR_RESET = \033[0m
COLOR_BOLD = \033[1m
COLOR_GREEN = \033[32m
COLOR_YELLOW = \033[33m
COLOR_BLUE = \033[34m
COLOR_CYAN = \033[36m

status: ## Show status of all services
	@echo "$(COLOR_BOLD)Service Status:$(COLOR_RESET)"
	@$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) ps --format "table {{.Name}}\t{{.Status}}\t{{.Ports}}"

build:
	@go build -o erajaya-store ./cmd

# Start all services
up:
	@echo "$(COLOR_GREEN)Starting all services...$(COLOR_RESET)"
	@$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) up -d
	@echo "$(COLOR_GREEN)✓ All services started$(COLOR_RESET)"
	@make status

# Stop all services
down:
	@echo "$(COLOR_YELLOW)Stopping all services...$(COLOR_RESET)"
	@$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) down
	@echo "$(COLOR_GREEN)✓ All services stopped$(COLOR_RESET)"

# Start PostgreSQL container
up-postgre:
	@echo "$(COLOR_GREEN)Starting PostgreSQL service...$(COLOR_RESET)"
	@$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) up -d postgres
	@echo "$(COLOR_GREEN)✓ PostgreSQL service started$(COLOR_RESET)"
	@make status

# Stop and remove PostgreSQL container
down-postgre:
	@echo "$(COLOR_YELLOW)Stopping PostgreSQL service...$(COLOR_RESET)"
	@$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) down postgres
	@echo "$(COLOR_GREEN)✓ PostgreSQL service stopped$(COLOR_RESET)"
