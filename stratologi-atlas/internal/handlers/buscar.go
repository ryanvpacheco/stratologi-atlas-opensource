package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/models"
	"github.com/stratologi/atlas/internal/repository"
)

// BuscarHandler holds dependencies for all /search endpoints.
type BuscarHandler struct {
	paisRepo   *repository.PaisRepository
	estadoRepo *repository.EstadoRepository
	cidadeRepo *repository.CidadeRepository
}

// NewBuscarHandler creates a new BuscarHandler.
func NewBuscarHandler(
	paisRepo *repository.PaisRepository,
	estadoRepo *repository.EstadoRepository,
	cidadeRepo *repository.CidadeRepository,
) *BuscarHandler {
	return &BuscarHandler{
		paisRepo:   paisRepo,
		estadoRepo: estadoRepo,
		cidadeRepo: cidadeRepo,
	}
}

// Pais handles GET /search/country?name=
// Performs case-insensitive search on both nome_pt and nome_en.
//
//	@Summary		Search countries by name
//	@Description	Performs a case-insensitive partial-match search (ILIKE) across both Portuguese (`nome_pt`) and English (`nome_en`) country name columns. The `name` parameter is required.
//	@Tags			Search
//	@Produce		json
//	@Param			name	query		string	true	"Name to search for (partial match)"
//	@Param			lang	query		string	false	"Response language"	Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.PaisSearchResponse	"Search results"
//	@Failure		400		{object}	models.ErrorResponse		"Missing or empty 'name' parameter"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/search/country [get]
func (h *BuscarHandler) Pais(c *gin.Context) {
	nome := c.Query("name")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "query parameter 'name' is required")
		return
	}
	lang := parseLang(c)

	paises, err := h.paisRepo.SearchByName(c.Request.Context(), nome)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "search failed")
		return
	}

	responses := make([]interface{}, len(paises))
	for i, p := range paises {
		r := p.ToResponse(lang)
		responses[i] = r
	}

	successSearch(c, responses, len(responses))
}

// Estado handles GET /search/state?name=
// Performs case-insensitive search on estado.nome.
//
//	@Summary		Search states by name
//	@Description	Performs a case-insensitive partial-match search (ILIKE) on the state name column. The `name` parameter is required.
//	@Tags			Search
//	@Produce		json
//	@Param			name	query		string	true	"Name to search for (partial match)"
//	@Param			lang	query		string	false	"Response language"	Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.EstadoSearchResponse	"Search results"
//	@Failure		400		{object}	models.ErrorResponse		"Missing or empty 'name' parameter"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/search/state [get]
func (h *BuscarHandler) Estado(c *gin.Context) {
	nome := c.Query("name")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "query parameter 'name' is required")
		return
	}
	lang := parseLang(c)

	estados, err := h.estadoRepo.SearchByName(c.Request.Context(), nome, nameField(lang))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "search failed")
		return
	}

	// Ensure a JSON array (not null) when there are no results.
	if estados == nil {
		estados = []models.Estado{}
	}

	successSearch(c, estados, len(estados))
}

// Cidade handles GET /search/city?name=
// Performs case-insensitive search on cidade.nome.
//
//	@Summary		Search cities by name
//	@Description	Performs a case-insensitive partial-match search (ILIKE) on the city name column. The `name` parameter is required.
//	@Tags			Search
//	@Produce		json
//	@Param			name	query		string	true	"Name to search for (partial match)"
//	@Param			lang	query		string	false	"Response language"	Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.CidadeSearchResponse	"Search results"
//	@Failure		400		{object}	models.ErrorResponse		"Missing or empty 'name' parameter"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/search/city [get]
func (h *BuscarHandler) Cidade(c *gin.Context) {
	nome := c.Query("name")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "query parameter 'name' is required")
		return
	}
	lang := parseLang(c)

	cidades, err := h.cidadeRepo.SearchByName(c.Request.Context(), nome, nameField(lang))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "search failed")
		return
	}

	// Ensure a JSON array (not null) when there are no results.
	if cidades == nil {
		cidades = []models.Cidade{}
	}

	successSearch(c, cidades, len(cidades))
}
