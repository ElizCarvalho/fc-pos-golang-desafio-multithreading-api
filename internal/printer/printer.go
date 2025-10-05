package printer

import (
	"fmt"

	"github.com/ElizCarvalho/fc-pos-golang-desafio-multithreading-api/internal/cep"
)

// Print exibe o resultado da busca de CEP de forma formatada
func Print(result cep.Response) {
	fmt.Println("=====================================")
	fmt.Printf("API mais rápida: %s\n", result.API)
	fmt.Println("=====================================")
	fmt.Printf("CEP:        %s\n", result.CEP)
	fmt.Printf("Estado:     %s\n", result.State)
	fmt.Printf("Cidade:     %s\n", result.City)
	fmt.Printf("Logradouro: %s\n", result.Street)
	fmt.Println("=====================================")
}
