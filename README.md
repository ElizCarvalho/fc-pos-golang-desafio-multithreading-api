# 🏁 Desafio Multithreading - Busca de CEP

> Sistema de busca de CEP que compete entre duas APIs (BrasilAPI e ViaCEP), retornando a resposta mais rápida com timeout de 1 segundo.

## 📌 Sobre

Projeto do **Desafio de Multithreading** da **Pós-Graduação FullCycle em Golang**. Demonstra concorrência em Go com requisições simultâneas a duas APIs de CEP.

### Requisitos Atendidos

- ✅ Requisições simultâneas para BrasilAPI e ViaCEP
- ✅ Retorna apenas a resposta mais rápida
- ✅ Timeout de 1 segundo
- ✅ Exibe dados completos do endereço
- ✅ Identifica qual API respondeu primeiro

## 🏗️ Estrutura

```bash
├── main.go                    # Entry point
├── internal/
│   ├── cep/                   # Lógica de busca (goroutines + channels)
│   └── printer/               # Formatação de saída
├── Makefile                   # Comandos úteis
└── go.mod
```

## 🚀 Como Usar

### Instalação

```bash
git clone https://github.com/ElizCarvalho/fc-pos-golang-desafio-multithreading-api.git
cd fc-pos-golang-desafio-multithreading-api

# Instale as dependências
make deps
```

### Executar

```bash
# Com Make
make run CEP=01153000

# Com Go
go run main.go 01153000
```

### Exemplos

**✅ Sucesso:**

```bash
$ go run main.go 01153000
=====================================
API mais rápida: BrasilAPI
=====================================
CEP:        01153000
Estado:     SP
Cidade:     São Paulo
Logradouro: Rua Vitorino Carmilo
=====================================
```

**⏱️ Timeout:**

```bash
$ go run main.go 00000000
Erro: timeout: nenhuma API respondeu em tempo hábil
```

**❌ Formato inválido:**

```bash
$ go run main.go 123
Erro: CEP inválido: deve conter 8 dígitos numéricos
```

## 🧪 Testes

```bash
make test           # Testa com múltiplos CEPs
make test-errors    # Testa casos de erro
make check          # Formata e valida código
```

## 🛠️ Comandos

| Comando | Descrição |
|---------|-----------|
| `make run` | Executa a aplicação |
| `make build` | Compila o binário |
| `make test` | Testes automatizados |
| `make clean` | Remove arquivos compilados |

## 🎓 Conceitos Aplicados

- **Goroutines** - Execução concorrente
- **Channels** - Comunicação entre goroutines
- **Select** - Race condition controlada
- **Context** - Timeout de 1 segundo

```go
// Exemplo: Select para pegar a primeira resposta
select {
case result := <-brasilAPIChan:
    return result, nil
case result := <-viaCEPChan:
    return result, nil
case <-ctx.Done():
    return Response{}, ErrTimeout
}
```

## 📚 APIs

- **BrasilAPI**: `https://brasilapi.com.br/api/cep/v1/{cep}`
- **ViaCEP**: `http://viacep.com.br/ws/{cep}/json/`

## 👨‍💻 Autor

**Eliz Carvalho** • [@ElizCarvalho](https://github.com/ElizCarvalho)

---

⭐ Desenvolvido com 💙 durante a Pós-Graduação FullCycle
