BINARY_NAME = habr-to-md-service
BACKEND_DIR = .
FRONTEND_DIR = ./frontend

.PHONY: all clean run build-backend build-frontend install-frontend dev-frontend dev-backend dev-all

all: build-frontend build-backend

build-backend:
	cd $(BACKEND_DIR) && go build -o $(BINARY_NAME) .

run-backend: build-backend
	cd $(BACKEND_DIR) && ./$(BINARY_NAME)

clean-backend:
	cd $(BACKEND_DIR) && rm -f $(BINARY_NAME)

install-frontend:
	cd $(FRONTEND_DIR) && bun install

build-frontend: install-frontend
	cd $(FRONTEND_DIR) && bun run build

dev-frontend:
	cd $(FRONTEND_DIR) && bun run dev

dev-backend:
	go run ${BACKEND_DIR}

dev-all: dev-backend dev-frontend

clean-frontend:
	cd $(FRONTEND_DIR) && rm -rf dist

clean: clean-backend clean-frontend

run: run-backend
