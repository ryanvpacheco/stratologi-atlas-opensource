package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/models"
	"github.com/stratologi/atlas/internal/repository"
)

// BuscarHandler holds dependencies for all /buscar endpoints.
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

// Pais handles GET /buscar/pais?nome=
// Performs case-insensitive search on both nome_pt and nome_en.
// Returns 400 when the ?nome parameter is missing or empty.
// Query params: ?nome=brasil&lang=pt
func (h *BuscarHandler) Pais(c *gin.Context) {
	nome := c.Query("nome")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "query parameter 'nome' is required")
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

// Estado handles GET /buscar/estado?nome=
// Performs case-insensitive search on estado.nome.
// Returns 400 when the ?nome parameter is missing or empty.
// Query params: ?nome=sao+paulo&lang=pt
func (h *BuscarHandler) Estado(c *gin.Context) {
	nome := c.Query("nome")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "query parameter 'nome' is required")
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

// Cidade handles GET /buscar/cidade?nome=
// Performs case-insensitive search on cidade.nome.
// Returns 400 when the ?nome parameter is missing or empty.
// Query params: ?nome=sao+paulo&lang=pt
func (h *BuscarHandler) Cidade(c *gin.Context) {
	nome := c.Query("nome")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "query parameter 'nome' is required")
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
