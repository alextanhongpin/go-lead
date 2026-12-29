include .env
export


run:
	go build -o ./tmp/main ./main.go
	./tmp/main


open:
	open http://localhost:8080


up:
	docker compose up -d


down:
	docker compose down


ctags:
	ctags -R .


test:
	gotest -v ./...


install:
	go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@latest


sqlc:
	go tool sqlc -f db/sqlc.yaml generate

.PHONY: db
db:
	docker compose exec db psql -U $(DB_USER) $(DB_NAME)


include Makefile.*.mk
