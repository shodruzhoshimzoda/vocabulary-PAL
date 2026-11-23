-include .env
export

.PHONY: migrate-create migrate-up migrate-down server-run

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

migrate-up:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set" && exit 1)
	@migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set" && exit 1)
	@migrate -path migrations -database "$(DATABASE_URL)" down 1

server-run:
	go run ./cmd/api