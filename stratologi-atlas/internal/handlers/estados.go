package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/repository"
)

// EstadoHandler holds dependencies for all /estados endpoints
// and the nested /paises/:id/estados endpoint.
type EstadoHandler struct {
	estadoRepo *repository.EstadoRepository
	paisRepo   *repository.PaisRepository
}

// NewEstadoHandler creates a new EstadoHandler.
func NewEstadoHandler(estadoRepo *repository.EstadoRepository, paisRepo *repository.PaisRepository) *EstadoHandler {
	return &EstadoHandler{estadoRepo: estadoRepo, paisRepo: paisRepo}
}

// List handles GET /estados
// Returns a paginated list of states joined with their localised country name.
//
//	@Summary		List states
//	@Description	Returns a paginated list of all states/provinces, joined with their localised country name. Use `lang=en` to receive country names in English.
//	@Tags			Estados
//	@Produce		json
//	@Param			page	query		int		false	"Page number (default: 1, min: 1)"			minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Param			lang	query		string	false	"Response language"							Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.EstadoListResponse	"Paginated list of states"
//	@Failure		400		{object}	models.ErrorResponse		"Invalid pagination parameters"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/estados [get]
func (h *EstadoHandler) List(c *gin.Context) {
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	estados, total, err := h.estadoRepo.ListAll(c.Request.Context(), nameField(lang), offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve states")
		return
	}

	successList(c, estados, buildPagination(page, limit, total))
}

// GetByID handles GET /estados/:id
// Returns a single state joined with its localised country name.
//
//	@Summary		Get state by ID
//	@Description	Returns a single state/province record identified by its numeric ID, joined with the localised country name.
//	@Tags			Estados
//	@Produce		json
//	@Param			id		path		int		true	"State ID"
//	@Param			lang	query		string	false	"Response language"	Enums(pt, en)	default(pt)
//	@Success		200		{object}	models.EstadoItemResponse	"State record"
//	@Failure		400		{object}	models.ErrorResponse		"Invalid ID"
//	@Failure		404		{object}	models.ErrorResponse		"State not found"
//	@Failure		500		{object}	models.ErrorResponse		"Internal server error"
//	@Router			/estados/{id} [get]
func (h *EstadoHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	lang := parseLang(c)

	estado, err := h.estadoRepo.GetByID(c.Request.Context(), id, nameField(lang))
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "state not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve state")
		return
	}

	successItem(c, estado)
}

// ListByPais handles GET /paises/:id/estados
// Returns all states that belong to the given country.
//
//	@Summary		List states by country
//	@Description	Returns all states/provinces that belong to the specified country. Returns 404 if the country ID does not exist. This endpoint returns the full list without pagination.
//	@Tags			Estados
//	@Produce		json
//	@Param			id	path		int	true	"Country ID"
//	@Success		200	{object}	models.EstadoListByPaisResponse	"List of states for the country"
//	@Failure		400	{object}	models.ErrorResponse			"Invalid country ID"
//	@Failure		404	{object}	models.ErrorResponse			"Country not found"
//	@Failure		500	{object}	models.ErrorResponse			"Internal server error"
//	@Router			/paises/{id}/estados [get]
func (h *EstadoHandler) ListByPais(c *gin.Context) {
	paisID, ok := parseID(c)
	if !ok {
		return
	}

	// Verify the country exists first to return a proper 404 instead of an empty list.
	_, err := h.paisRepo.GetByID(c.Request.Context(), paisID)
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "country not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to verify country")
		return
	}

	estados, err := h.estadoRepo.ListByPaisID(c.Request.Context(), paisID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve states for country")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(estados),
		"data":    estados,
	})
}
