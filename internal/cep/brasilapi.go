package cep

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func FetchBrasilAPI(ctx context.Context, cep string) Response {

	if !cepRegex.MatchString(cep) {
		return Response{
			API:     BrasilAPIName,
			Message: "CEP inválido: deve conter 8 dígitos numéricos",
		}
	}

	url := fmt.Sprintf("%s/%s", GetBrasilAPIURL(), cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Response{
			API:     BrasilAPIName,
			Message: fmt.Sprintf("Erro ao criar requisição: %v", err),
		}
	}

	req.Header.Set("User-Agent", userAgent)
	resp, err := httpClient.Do(req)
	if err != nil {
		return Response{
			API:     BrasilAPIName,
			Message: fmt.Sprintf("Erro ao fazer requisição: %v", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Response{
			API:     BrasilAPIName,
			Message: fmt.Sprintf("Status code: %d", resp.StatusCode),
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{
			API:     BrasilAPIName,
			Message: fmt.Sprintf("Erro ao ler resposta: %v", err),
		}
	}

	var data BrasilAPIResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return Response{
			API:     BrasilAPIName,
			Message: fmt.Sprintf("Erro ao fazer parse do JSON: %v", err),
		}
	}

	return Response{
		API:    BrasilAPIName,
		CEP:    data.Cep,
		State:  data.State,
		City:   data.City,
		Street: data.Street,
	}
}
