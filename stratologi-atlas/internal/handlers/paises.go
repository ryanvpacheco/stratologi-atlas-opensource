package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/repository"
)

// PaisHandler holds dependencies for all /paises endpoints.
type PaisHandler struct {
	repo *repository.PaisRepository
}

// NewPaisHandler creates a new PaisHandler.
func NewPaisHandler(repo *repository.PaisRepository) *PaisHandler {
	return &PaisHandler{repo: repo}
}

// List handles GET /paises
// Returns a paginated list of countries ordered by nome_pt.
// Query params: ?page=1&limit=20&lang=pt
func (h *PaisHandler) List(c *gin.Context) {
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	paises, total, err := h.repo.ListAll(c.Request.Context(), offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve countries")
		return
	}

	responses := make([]interface{}, len(paises))
	for i, p := range paises {
		r := p.ToResponse(lang)
		responses[i] = r
	}

	successList(c, responses, buildPagination(page, limit, total))
}

// GetByID handles GET /paises/:id
// Returns a single country by ID.
// Query params: ?lang=pt
func (h *PaisHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	pais, err := h.repo.GetByID(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "country not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve country")
		return
	}

	successItem(c, pais.ToResponse(lang))
}
