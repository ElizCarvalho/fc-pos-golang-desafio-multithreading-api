package cep

import (
	"net/http"
	"os"
	"regexp"
)

const (
	BrasilAPIName = "BrasilAPI"
	ViaCEPName    = "ViaCEP"

	defaultBrasilAPIURL = "https://brasilapi.com.br/api/cep/v1"
	defaultViaCEPURL    = "http://viacep.com.br/ws"

	userAgent = "CEP-Finder/1.0"
)

var (
	httpClient = &http.Client{}

	cepRegex = regexp.MustCompile(`^\d{8}$`)
)

func GetBrasilAPIURL() string {
	if url := os.Getenv("BRASILAPI_URL"); url != "" {
		return url
	}
	return defaultBrasilAPIURL
}

func GetViaCEPURL() string {
	if url := os.Getenv("VIACEP_URL"); url != "" {
		return url
	}
	return defaultViaCEPURL
}
