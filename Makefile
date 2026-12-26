BINARY_NAME = denlab
BACKEND_DIR = .
FRONTEND_DIR = ./frontend

.PHONY: all clean run test build-backend build-frontend build-data build-seo install-frontend dev-frontend dev-backend dev-all

all: build-frontend build-backend

build-data:
	go run ./cmd/fetchprojects

build-seo:
	go run ./cmd/genseo

build-backend:
	cd $(BACKEND_DIR) && go build -ldflags="-s -w" -o $(BINARY_NAME) .

run-backend: build-backend
	cd $(BACKEND_DIR) && ./$(BINARY_NAME)

clean-backend:
	cd $(BACKEND_DIR) && rm -f $(BINARY_NAME)

install-frontend:
	cd $(FRONTEND_DIR) && bun install

build-frontend: install-frontend build-data build-seo
	cd $(FRONTEND_DIR) && bun run build

dev-frontend:
	cd $(FRONTEND_DIR) && bun run dev

dev-backend:
	go run ${BACKEND_DIR}

dev-all: dev-backend dev-frontend

test:
	go test ./internal/... ./cmd/...

clean-frontend:
	cd $(FRONTEND_DIR) && rm -rf dist

clean: clean-backend clean-frontend

run: run-backend
