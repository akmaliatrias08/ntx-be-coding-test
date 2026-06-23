.PHONY: all dev down test

all: dev

dev:
	@[ -f .env ] || cp .env.example .env
	docker compose up -d
	go run .

down:
	docker compose down

# Evaluator only — requires server already running at :8080
test:
	go test ./test/... -v -count=1
