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
//
//	@Summary		List countries
//	@Description	Returns a paginated list of all countries ordered by Portuguese name. Use `lang=en` to receive localised names in English.
//	@Tags			Países
//	@Produce		json
//	@Param			page	query		int		false	"Page number (default: 1, min: 1)"			minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Param			lang	query		string	false	"Response language"							Enums(pt, en)	default(pt)
//	@Success		200		{object}	map[string]interface{}	"Paginated list of countries"
//	@Failure		400		{object}	map[string]interface{}	"Invalid pagination parameters"
//	@Failure		500		{object}	map[string]interface{}	"Internal server error"
//	@Router			/paises [get]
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
//
//	@Summary		Get country by ID
//	@Description	Returns a single country record identified by its numeric ID. Use `lang=en` to receive the localised English name in the `nome` field.
//	@Tags			Países
//	@Produce		json
//	@Param			id		path		int		true	"Country ID"
//	@Param			lang	query		string	false	"Response language"	Enums(pt, en)	default(pt)
//	@Success		200		{object}	map[string]interface{}	"Country record"
//	@Failure		400		{object}	map[string]interface{}	"Invalid ID"
//	@Failure		404		{object}	map[string]interface{}	"Country not found"
//	@Failure		500		{object}	map[string]interface{}	"Internal server error"
//	@Router			/paises/{id} [get]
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
