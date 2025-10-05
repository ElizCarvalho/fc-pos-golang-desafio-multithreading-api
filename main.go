package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ElizCarvalho/fc-pos-golang-desafio-multithreading-api/internal/cep"
	"github.com/ElizCarvalho/fc-pos-golang-desafio-multithreading-api/internal/printer"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run main.go <CEP>")
		fmt.Println("Exemplo: go run main.go 01153000")
		os.Exit(1)
	}

	cepInput := os.Args[1]

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	result, err := cep.FetchFastest(ctx, cepInput)
	if err != nil {
		fmt.Printf("Erro: %v\n", err)
		os.Exit(1)
	}

	printer.Print(result)
}
