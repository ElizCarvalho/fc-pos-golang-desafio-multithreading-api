package cep

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func FetchViaCEP(ctx context.Context, cep string) Response {

	if !cepRegex.MatchString(cep) {
		return Response{
			API:     ViaCEPName,
			Message: "CEP inválido: deve conter 8 dígitos numéricos",
		}
	}

	url := fmt.Sprintf("%s/%s/json/", GetViaCEPURL(), cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Response{
			API:     ViaCEPName,
			Message: fmt.Sprintf("Erro ao criar requisição: %v", err),
		}
	}

	req.Header.Set("User-Agent", userAgent)
	resp, err := httpClient.Do(req)
	if err != nil {
		return Response{
			API:     ViaCEPName,
			Message: fmt.Sprintf("Erro ao fazer requisição: %v", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Response{
			API:     ViaCEPName,
			Message: fmt.Sprintf("Status code: %d", resp.StatusCode),
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{
			API:     ViaCEPName,
			Message: fmt.Sprintf("Erro ao ler resposta: %v", err),
		}
	}

	var data ViaCEPResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return Response{
			API:     ViaCEPName,
			Message: fmt.Sprintf("Erro ao fazer parse do JSON: %v", err),
		}
	}

	if data.Cep == "" {
		return Response{
			API:     ViaCEPName,
			Message: "CEP não encontrado",
		}
	}

	return Response{
		API:    ViaCEPName,
		CEP:    data.Cep,
		State:  data.Uf,
		City:   data.Localidade,
		Street: data.Logradouro,
	}
}
