package cep

import (
	"context"
	"errors"
)

var (
	ErrTimeout = errors.New("timeout: nenhuma API respondeu em tempo hábil")
)

// FetchFastest busca o CEP nas duas APIs simultaneamente e retorna a resposta mais rápida
// Usa goroutines para execução paralela e select para race condition controlada
func FetchFastest(ctx context.Context, cep string) (Response, error) {
	brasilAPIChan := make(chan Response, 1)
	viaCEPChan := make(chan Response, 1)

	go func() {
		response := FetchBrasilAPI(ctx, cep)
		brasilAPIChan <- response
	}()

	go func() {
		response := FetchViaCEP(ctx, cep)
		viaCEPChan <- response
	}()

	select {
	case result := <-brasilAPIChan: // BrasilAPI respondeu primeiro
		if result.Message != "" { // Se teve erro, tenta aguardar a outra API
			select {
			case viaCEPResult := <-viaCEPChan:
				if viaCEPResult.Message == "" { // Se a ViaCEP respondeu, retorna a resposta
					return viaCEPResult, nil
				}
				return result, errors.New(result.Message) // Ambas falharam, retorna o erro da primeira
			case <-ctx.Done():
				return result, errors.New(result.Message) // Ambas falharam, retorna o erro da primeira
			}
		}
		return result, nil

	case result := <-viaCEPChan: // ViaCEP respondeu primeiro
		if result.Message != "" { // Se teve erro, tenta aguardar a outra API
			select {
			case brasilAPIResult := <-brasilAPIChan:
				if brasilAPIResult.Message == "" { // Se a BrasilAPI respondeu, retorna a resposta
					return brasilAPIResult, nil
				}
				return result, errors.New(result.Message) // Ambas falharam, retorna o erro da primeira
			case <-ctx.Done():
				return result, errors.New(result.Message) // Timeout esperando a segunda API
			}
		}
		return result, nil

	case <-ctx.Done():
		return Response{}, ErrTimeout // Timeout: nenhuma API respondeu a tempo
	}
}
