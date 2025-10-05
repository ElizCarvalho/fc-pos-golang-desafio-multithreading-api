# ==============================================================================
# Variáveis
# ==============================================================================
APP_NAME=cep-finder
CEP?=01153000

# Cores
BLUE=\033[0;34m
GREEN=\033[0;32m
RED=\033[0;31m
YELLOW=\033[0;33m
NC=\033[0m

# ==============================================================================
# Comandos de Desenvolvimento
# ==============================================================================
.PHONY: run build test clean fmt lint

run: ## Executa a aplicação
	@echo "$(BLUE)🚀 Buscando CEP $(CEP)...$(NC)"
	@go run main.go $(CEP)

build: ## Compila a aplicação
	@echo "$(BLUE)🔨 Compilando aplicação...$(NC)"
	@go build -o $(APP_NAME) main.go
	@echo "$(GREEN)✓ Compilação concluída: ./$(APP_NAME)$(NC)"

test: ## Testa com diferentes CEPs
	@echo "$(BLUE)🧪 Testando com diferentes CEPs...$(NC)"
	@echo ""
	@echo "$(YELLOW)Teste 1: CEP válido (São Paulo - 01153000)$(NC)"
	@go run main.go 01153000
	@echo ""
	@echo "$(YELLOW)Teste 2: CEP válido (Curitiba - 80060140)$(NC)"
	@go run main.go 80060140
	@echo ""
	@echo "$(YELLOW)Teste 3: CEP válido (Rio de Janeiro - 20040020)$(NC)"
	@go run main.go 20040020
	@echo ""
	@echo "$(GREEN)✓ Testes concluídos$(NC)"

test-errors: ## Testa casos de erro
	@echo "$(BLUE)🧪 Testando casos de erro...$(NC)"
	@echo ""
	@echo "$(YELLOW)Teste 1: Sem argumentos$(NC)"
	@go run main.go || true
	@echo ""
	@echo "$(YELLOW)Teste 2: CEP com formato inválido$(NC)"
	@go run main.go 123 || true
	@echo ""
	@echo "$(YELLOW)Teste 3: CEP inexistente$(NC)"
	@go run main.go 00000000 || true
	@echo ""
	@echo "$(GREEN)✓ Testes de erro concluídos$(NC)"

fmt: ## Formata o código
	@echo "$(BLUE)🎨 Formatando código...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)✓ Código formatado$(NC)"

lint: ## Executa verificações de código
	@echo "$(BLUE)🔍 Verificando código...$(NC)"
	@go vet ./...
	@echo "$(GREEN)✓ Verificação concluída$(NC)"

clean: ## Remove arquivos compilados
	@echo "$(BLUE)🧹 Limpando arquivos...$(NC)"
	@rm -f $(APP_NAME)
	@echo "$(GREEN)✓ Limpeza concluída$(NC)"

deps: ## Baixa e organiza dependências
	@echo "$(BLUE)📦 Baixando dependências...$(NC)"
	@go mod tidy
	@go mod download
	@echo "$(GREEN)✓ Dependências atualizadas$(NC)"

# ==============================================================================
# Comandos de Validação
# ==============================================================================
.PHONY: check

check: fmt lint ## Executa formatação e lint
	@echo "$(GREEN)✓ Verificações concluídas com sucesso$(NC)"

# ==============================================================================
# Ajuda
# ==============================================================================
.PHONY: help

help: ## Mostra essa ajuda
	@echo "$(BLUE)Comandos disponíveis:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-15s$(NC) %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
