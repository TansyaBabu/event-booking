.PHONY: generate tidy migrate migrate-sql run test demo

generate:        ## generate Ent code from ent/schema
	go generate ./ent

tidy:
	go mod tidy

migrate:         ## apply the Ent schema to PostgreSQL
	go run ./cmd/migrate

migrate-sql:     ## print the migration SQL without applying it
	go run ./cmd/migrate -dry-run

run:             ## start the API on :8080 (auto-migrates)
	go run ./cmd/server

test:            ## unit tests for the service layer
	go test ./internal/...

demo:            ## curl walkthrough of success and failure cases
	./scripts/demo.sh
