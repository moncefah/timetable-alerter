SHELL := /bin/bash
CONFIG_API_DIR := services/config-api
TIMETABLE_API_DIR := services/timetable-api
SCHEDULER_DIR := services/scheduler
ALERTER_DIR := services/alerter
.PHONY: up down deps run-config run-timetable run-scheduler run-alerter fmt lint test
deps:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/nats-io/natscli/nats@latest
up: ; cd infra && docker compose up -d
down: ; cd infra && docker compose down
run-config: ; cd $(CONFIG_API_DIR) && go run ./cmd/main.go
run-timetable: ; cd $(TIMETABLE_API_DIR) && go run ./cmd/main.go
run-scheduler: ; cd $(SCHEDULER_DIR) && go run ./cmd/main.go
run-alerter: ; cd $(ALERTER_DIR) && go run ./cmd/main.go
fmt: ; go fmt ./...
lint: ; go vet ./...
test: ; go test ./...
