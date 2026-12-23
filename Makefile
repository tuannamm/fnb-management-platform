# Short commands (docs-en/code-structure.md). The values below are for a local computer with invented data only.
export DATABASE_OWNER_URL ?= postgres://owner:owner@127.0.0.1:54329/fnb?sslmode=disable
export DATABASE_URL ?= postgres://fnb_app:local@127.0.0.1:54329/fnb?sslmode=disable
export LISTEN_ADDRESS ?= 127.0.0.1:8080

OAPI := go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0
SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

.PHONY: dev migrate generate check check-server check-web check-browser check-generated

dev: migrate web/node_modules
	@echo "Platform Admin http://localhost:5173 · Business http://localhost:5174 · Ctrl+C stops all"
	@$(MAKE) -j3 --no-print-directory dev-server dev-platform dev-business

dev-server:
	cd server && go run ./cmd/server
dev-platform:
	cd web && npm run dev -w @fnb/platform
dev-business:
	cd web && npm run dev -w @fnb/business

migrate:
	docker compose -f deploy/compose.yaml up -d --wait
	cd server && go run ./cmd/admin migrate

web/node_modules: web/package-lock.json
	cd web && npm ci
	@touch $@

generate:
	cd server && $(OAPI) -config oapi-codegen.yaml ../api/openapi.yaml && $(SQLC) generate
	cd web && npm run generate

# "make -j4 check" runs the groups at the same time.
check: check-server check-web check-browser check-generated

check-server:
	@test -z "$$(cd server && gofmt -l .)" || { echo "run gofmt:"; cd server && gofmt -l .; exit 1; }
	cd server && go vet ./... && go test -race ./...
check-web: web/node_modules
	cd web && npm run types && npm run build
check-browser: web/node_modules
	cd web && npm run test:browser
# Generated code must match its source. It is created again in a copy, so other checks can run at the same time.
check-generated:
	@dir=$$(mktemp -d) && trap 'rm -rf "$$dir"' EXIT && mkdir -p "$$dir/web/packages/api/src" && cp -R api server Makefile "$$dir" && cp web/package.json "$$dir/web" && \
	$(MAKE) --no-print-directory -C "$$dir" generate && \
	diff -r server/internal "$$dir/server/internal" && diff web/packages/api/src/schema.gen.ts "$$dir/web/packages/api/src/schema.gen.ts" && echo "generated code is up to date"
