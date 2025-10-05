package cep

// ViaCEPResponse representa a resposta da API ViaCEP
type ViaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

// BrasilAPIResponse representa a resposta da API BrasilAPI
type BrasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
}

// Response representa a resposta unificada de qualquer API
type Response struct {
	API     string // Nome da API que respondeu
	CEP     string // CEP consultado
	State   string // Estado
	City    string // Cidade
	Street  string // Logradouro/Rua
	Message string // Mensagem de erro (vazio se sucesso)
}
