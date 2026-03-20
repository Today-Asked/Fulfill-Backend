# Makefile
include .env

migrate-create:
	goose -dir $(CURDIR)/internal/migration create $(m) sql

run:
	go cmd/server/main.go