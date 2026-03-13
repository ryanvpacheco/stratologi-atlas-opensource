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
// Query params: ?page=1&limit=20&lang=pt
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
// Query params: ?lang=pt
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
