.PHONY: up down migrate run test

up:
	docker-compose up -d

down:
	docker-compose down

migrate:
	# Using simple psql for migrations in this test assignment
	docker exec -i withdrawal-postgres psql -U user -d withdrawal_db < migrations/000001_initial_schema.up.sql

run:
	API_BEARER_TOKEN=fixed-secret-token DATABASE_URL=postgres://user:password@localhost:5432/withdrawal_db?sslmode=disable go run cmd/api/main.go

test:
	go test -v ./...
