# Makefile
-include .env

migrate-create:
	goose -dir $(CURDIR)/internal/migration create $(m) sql

run:
	go run ./cmd/server

seed:
	go run ./cmd/seed
