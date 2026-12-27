.PHONY: up down test web backup
up:
	docker compose up -d --build
down:
	docker compose down
test:
	cd services && go test ./...
	pnpm --filter web run typecheck
web:
	pnpm --filter web run dev
backup:
	docker compose exec -T postgres pg_dump -U lotnight lotnight > lotnight-backup.sql
