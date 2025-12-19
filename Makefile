.PHONY: build clean install test run-example help

BINARY_NAME=jr
BUILD_DIR=bin
INSTALL_PATH=/usr/local/bin

# Colores para output
GREEN=\033[0;32m
YELLOW=\033[0;33m
NC=\033[0m # No Color

help: ## Mostrar ayuda
	@echo "$(GREEN)Job Runner - Comandos disponibles:$(NC)"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-15s$(NC) %s\n", $$1, $$2}'

build: ## Compilar el binario
	@echo "$(GREEN)Compilando Job Runner...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/jobrunner/main.go
	@echo "$(GREEN)✓ Compilación completada: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

install: build ## Instalar en sistema (requiere sudo)
	@echo "$(GREEN)Instalando en $(INSTALL_PATH)...$(NC)"
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/
	@echo "$(GREEN)✓ Instalado correctamente$(NC)"

clean: ## Limpiar archivos compilados
	@echo "$(YELLOW)Limpiando...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -f $(BINARY_NAME)
	@echo "$(GREEN)✓ Limpieza completada$(NC)"

deps: ## Descargar dependencias
	@echo "$(GREEN)Descargando dependencias...$(NC)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)✓ Dependencias actualizadas$(NC)"

test: ## Ejecutar tests
	@echo "$(GREEN)Ejecutando tests...$(NC)"
	@go test -v ./...

run-example: build ## Ejecutar ejemplo de workflow
	@echo "$(GREEN)Ejecutando workflow de ejemplo...$(NC)"
	@$(BUILD_DIR)/$(BINARY_NAME) run --workflow examples/workflow.yaml

run-simple: build ## Ejecutar job simple de prueba
	@echo "$(GREEN)Ejecutando job simple...$(NC)"
	@$(BUILD_DIR)/$(BINARY_NAME) run --image alpine --cmd "echo 'Hello from Job Runner!'"

list: build ## Listar todos los jobs
	@$(BUILD_DIR)/$(BINARY_NAME) list

docker-check: ## Verificar que Docker está corriendo
	@echo "$(GREEN)Verificando Docker...$(NC)"
	@docker ps > /dev/null 2>&1 && echo "$(GREEN)✓ Docker está corriendo$(NC)" || echo "$(YELLOW)✗ Docker no está disponible$(NC)"

setup: deps docker-check ## Configurar proyecto (deps + verificar Docker)
	@echo "$(GREEN)✓ Setup completado$(NC)"

.DEFAULT_GOAL := help
