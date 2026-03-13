package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/repository"
)

// CidadeHandler holds dependencies for all /cidades endpoints
// and the nested /paises/:id/cidades and /estados/:id/cidades endpoints.
type CidadeHandler struct {
	cidadeRepo *repository.CidadeRepository
	paisRepo   *repository.PaisRepository
	estadoRepo *repository.EstadoRepository
}

// NewCidadeHandler creates a new CidadeHandler.
func NewCidadeHandler(
	cidadeRepo *repository.CidadeRepository,
	paisRepo *repository.PaisRepository,
	estadoRepo *repository.EstadoRepository,
) *CidadeHandler {
	return &CidadeHandler{
		cidadeRepo: cidadeRepo,
		paisRepo:   paisRepo,
		estadoRepo: estadoRepo,
	}
}

// List handles GET /cidades
// Returns a paginated list of cities joined with estado and country names.
//
//	@Summary		List cities
//	@Description	Returns a paginated list of all cities, joined with their state and localised country names. Use `lang=en` to receive country names in English.
//	@Tags			Cidades
//	@Produce		json
//	@Param			page	query		int		false	"Page number (default: 1, min: 1)"			minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Param			lang	query		string	false	"Response language"							Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.CidadeListResponse	"Paginated list of cities"
//	@Failure		400		{object}	models.ErrorResponse		"Invalid pagination parameters"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/cidades [get]
func (h *CidadeHandler) List(c *gin.Context) {
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	cidades, total, err := h.cidadeRepo.ListAll(c.Request.Context(), nameField(lang), offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve cities")
		return
	}

	successList(c, cidades, buildPagination(page, limit, total))
}

// GetByID handles GET /cidades/:id
// Returns a single city joined with its estado and localised country name.
//
//	@Summary		Get city by ID
//	@Description	Returns a single city record identified by its numeric ID, joined with the state and localised country name.
//	@Tags			Cidades
//	@Produce		json
//	@Param			id		path		int		true	"City ID"
//	@Param			lang	query		string	false	"Response language"	Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.CidadeItemResponse	"City record"
//	@Failure		400		{object}	models.ErrorResponse		"Invalid ID"
//	@Failure		404		{object}	models.ErrorResponse		"City not found"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/cidades/{id} [get]
func (h *CidadeHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	cidade, err := h.cidadeRepo.GetByID(c.Request.Context(), id, nameField(lang))
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "city not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve city")
		return
	}

	successItem(c, cidade)
}

// ListByPais handles GET /paises/:id/cidades
// Returns a paginated list of cities that belong to the given country.
//
//	@Summary		List cities by country
//	@Description	Returns a paginated list of cities that belong to the specified country. Returns 404 if the country ID does not exist.
//	@Tags			Cidades
//	@Produce		json
//	@Param			id		path		int		true	"Country ID"
//	@Param			page	query		int		false	"Page number (default: 1, min: 1)"			minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Param			lang	query		string	false	"Response language"							Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.CidadeListResponse	"Paginated list of cities for the country"
//	@Failure		400		{object}	models.ErrorResponse		"Invalid country ID or pagination parameters"
//	@Failure		404		{object}	models.ErrorResponse		"Country not found"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/paises/{id}/cidades [get]
func (h *CidadeHandler) ListByPais(c *gin.Context) {
	paisID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	// Verify the country exists to return a proper 404 instead of an empty list.
	_, err := h.paisRepo.GetByID(c.Request.Context(), paisID)
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "country not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to verify country")
		return
	}

	cidades, total, err := h.cidadeRepo.ListByPaisID(c.Request.Context(), paisID, nameField(lang), offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve cities for country")
		return
	}

	successList(c, cidades, buildPagination(page, limit, total))
}

// ListByEstado handles GET /estados/:id/cidades
// Returns a paginated list of cities that belong to the given state.
//
//	@Summary		List cities by state
//	@Description	Returns a paginated list of cities that belong to the specified state/province. Returns 404 if the state ID does not exist.
//	@Tags			Cidades
//	@Produce		json
//	@Param			id		path		int		true	"State ID"
//	@Param			page	query		int		false	"Page number (default: 1, min: 1)"			minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Param			lang	query		string	false	"Response language"							Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.CidadeListResponse	"Paginated list of cities for the state"
//	@Failure		400		{object}	models.ErrorResponse		"Invalid state ID or pagination parameters"
//	@Failure		404		{object}	models.ErrorResponse		"State not found"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/estados/{id}/cidades [get]
func (h *CidadeHandler) ListByEstado(c *gin.Context) {
	estadoID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	// Verify the state exists to return a proper 404 instead of an empty list.
	_, err := h.estadoRepo.GetByID(c.Request.Context(), estadoID, nameField(lang))
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "state not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to verify state")
		return
	}

	cidades, total, err := h.cidadeRepo.ListByEstadoID(c.Request.Context(), estadoID, nameField(lang), offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve cities for state")
		return
	}

	successList(c, cidades, buildPagination(page, limit, total))
}
