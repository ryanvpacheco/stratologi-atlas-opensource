package models

// ---------------------------------------------------------------------------
// Shared envelope types used exclusively for Swagger/OpenAPI schema generation.
// The actual runtime responses are built with gin.H in the handler layer, but
// swag cannot introspect map[string]interface{} — it emits {"additionalProp1":{}}
// instead of a real schema. These named structs give swag the type information
// it needs without changing any runtime behaviour.
// ---------------------------------------------------------------------------

// PaginationMeta holds pagination metadata attached to every list response.
type PaginationMeta struct {
	// Current page number (1-based).
	Page int `json:"page" example:"1"`
	// Number of items per page.
	Limit int `json:"limit" example:"20"`
	// Total number of items across all pages.
	Total int `json:"total" example:"195"`
	// Total number of pages.
	TotalPages int `json:"total_pages" example:"10"`
}

// ErrorResponse is the envelope returned on 4xx and 5xx responses.
type ErrorResponse struct {
	// Always false on error responses.
	Success bool `json:"success" example:"false"`
	// Human-readable error description.
	Error string `json:"error" example:"country not found"`
}

// HealthResponse is the envelope returned by GET /health.
type HealthResponse struct {
	// "ok" when all systems are operational, "degraded" otherwise.
	Status string `json:"status" example:"ok"`
	// "ok" when the database is reachable, "unreachable" otherwise.
	Database string `json:"database" example:"ok"`
	// RFC 3339 timestamp of the health check.
	Timestamp string `json:"timestamp" example:"2026-03-13T12:00:00Z"`
}

// ---------------------------------------------------------------------------
// Pais (Country) response envelopes
// ---------------------------------------------------------------------------

// PaisItemResponse wraps a single PaisResponse in the standard success envelope.
type PaisItemResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// The country record.
	Data PaisResponse `json:"data"`
}

// PaisListResponse wraps a slice of PaisResponse with pagination metadata.
type PaisListResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// Array of country records.
	Data []PaisResponse `json:"data"`
	// Pagination metadata.
	Pagination PaginationMeta `json:"pagination"`
}

// PaisSearchResponse wraps search results for countries.
type PaisSearchResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// Number of results returned.
	Count int `json:"count" example:"3"`
	// Array of matching country records.
	Data []PaisResponse `json:"data"`
}

// ---------------------------------------------------------------------------
// Estado (State) response envelopes
// ---------------------------------------------------------------------------

// EstadoItemResponse wraps a single Estado in the standard success envelope.
type EstadoItemResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// The state record.
	Data Estado `json:"data"`
}

// EstadoListResponse wraps a slice of Estado with pagination metadata.
type EstadoListResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// Array of state records.
	Data []Estado `json:"data"`
	// Pagination metadata.
	Pagination PaginationMeta `json:"pagination"`
}

// EstadoListByPaisResponse wraps the full (non-paginated) list of states for a country.
type EstadoListByPaisResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// Total number of states returned.
	Count int `json:"count" example:"27"`
	// Array of state records belonging to the country.
	Data []Estado `json:"data"`
}

// EstadoSearchResponse wraps search results for states.
type EstadoSearchResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// Number of results returned.
	Count int `json:"count" example:"5"`
	// Array of matching state records.
	Data []Estado `json:"data"`
}

// ---------------------------------------------------------------------------
// Cidade (City) response envelopes
// ---------------------------------------------------------------------------

// CidadeItemResponse wraps a single Cidade in the standard success envelope.
type CidadeItemResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// The city record.
	Data Cidade `json:"data"`
}

// CidadeListResponse wraps a slice of Cidade with pagination metadata.
type CidadeListResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// Array of city records.
	Data []Cidade `json:"data"`
	// Pagination metadata.
	Pagination PaginationMeta `json:"pagination"`
}

// CidadeSearchResponse wraps search results for cities.
type CidadeSearchResponse struct {
	// Always true on success.
	Success bool `json:"success" example:"true"`
	// Number of results returned.
	Count int `json:"count" example:"12"`
	// Array of matching city records.
	Data []Cidade `json:"data"`
}

// ---------------------------------------------------------------------------
// Bairro (Neighborhood) response envelopes
// ---------------------------------------------------------------------------

// BairroItemResponse wraps a single Bairro in the standard success envelope.
type BairroItemResponse struct {
	Success bool   `json:"success" example:"true"`
	Data    Bairro `json:"data"`
}

// BairroListResponse wraps a slice of Bairro with pagination metadata.
type BairroListResponse struct {
	Success    bool           `json:"success" example:"true"`
	Data       []Bairro       `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// ---------------------------------------------------------------------------
// Logradouro (Street) response envelopes
// ---------------------------------------------------------------------------

// LogradouroItemResponse wraps a single Logradouro in the standard success envelope.
type LogradouroItemResponse struct {
	Success bool       `json:"success" example:"true"`
	Data    Logradouro `json:"data"`
}

// LogradouroListResponse wraps a slice of Logradouro with pagination metadata.
type LogradouroListResponse struct {
	Success    bool           `json:"success" example:"true"`
	Data       []Logradouro   `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// ---------------------------------------------------------------------------
// CEP (Postal Code) response envelopes
// ---------------------------------------------------------------------------

// CEPItemResponse wraps a single CEP in the standard success envelope.
type CEPItemResponse struct {
	Success bool `json:"success" example:"true"`
	Data    CEP  `json:"data"`
}

// CEPListResponse wraps a slice of CEP with pagination metadata.
type CEPListResponse struct {
	Success    bool           `json:"success" example:"true"`
	Data       []CEP          `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}
