package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const viaCEPBaseURL = "https://viacep.com.br/ws/%s/json/"

// ViaCEPResponse represents the response from the ViaCEP API.
type ViaCEPResponse struct {
	CEP         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	UF          string `json:"uf"`
	IBGE        string `json:"ibge"`
	DDD         string `json:"ddd"`
	Erro        bool   `json:"erro"`
}

// ViaCEPService fetches postal code data from the ViaCEP public API.
type ViaCEPService struct {
	client *http.Client
}

// NewViaCEPService creates a new ViaCEPService with a default HTTP client.
func NewViaCEPService() *ViaCEPService {
	return &ViaCEPService{
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// Fetch retrieves postal code information from ViaCEP.
// Returns nil, nil when the CEP does not exist.
func (s *ViaCEPService) Fetch(ctx context.Context, cep string) (*ViaCEPResponse, error) {
	url := fmt.Sprintf(viaCEPBaseURL, cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("viacep: build request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("viacep: http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest {
		return nil, nil // CEP inválido
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("viacep: unexpected status %d", resp.StatusCode)
	}

	var result ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("viacep: decode response: %w", err)
	}

	if result.Erro {
		return nil, nil // CEP não encontrado
	}

	// Normaliza CEP removendo hífen
	result.CEP = strings.ReplaceAll(result.CEP, "-", "")

	return &result, nil
}
