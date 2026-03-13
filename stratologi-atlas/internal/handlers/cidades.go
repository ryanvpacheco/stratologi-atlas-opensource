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
// Query params: ?page=1&limit=20&lang=pt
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
// Query params: ?lang=pt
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
// Query params: ?page=1&limit=20&lang=pt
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
// Query params: ?page=1&limit=20&lang=pt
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
