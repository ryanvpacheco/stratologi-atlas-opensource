package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/repository"
)

// BairroHandler holds dependencies for all /neighborhoods endpoints.
type BairroHandler struct {
	bairroRepo   *repository.BairroRepository
	cidadeRepo   *repository.CidadeRepository
	estadoRepo   *repository.EstadoRepository
}

// NewBairroHandler creates a new BairroHandler.
func NewBairroHandler(
	bairroRepo *repository.BairroRepository,
	cidadeRepo *repository.CidadeRepository,
	estadoRepo *repository.EstadoRepository,
) *BairroHandler {
	return &BairroHandler{
		bairroRepo: bairroRepo,
		cidadeRepo: cidadeRepo,
		estadoRepo: estadoRepo,
	}
}

// List handles GET /neighborhoods
//
//	@Summary		List neighborhoods
//	@Description	Returns a paginated list of all neighborhoods (Brazil only).
//	@Tags			Neighborhoods
//	@Produce		json
//	@Param			page	query		int		false	"Page number (default: 1)"	minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.BairroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/neighborhoods [get]
func (h *BairroHandler) List(c *gin.Context) {
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}

	bairros, total, err := h.bairroRepo.ListAll(c.Request.Context(), offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve neighborhoods")
		return
	}

	successList(c, bairros, buildPagination(page, limit, total))
}

// GetByID handles GET /neighborhoods/:id
//
//	@Summary		Get neighborhood by ID
//	@Description	Returns a single neighborhood record identified by its numeric ID.
//	@Tags			Neighborhoods
//	@Produce		json
//	@Param			id	path		int	true	"Neighborhood ID"
//	@Success		200	{object}	models.BairroItemResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/neighborhoods/{id} [get]
func (h *BairroHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	bairro, err := h.bairroRepo.GetByID(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "neighborhood not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve neighborhood")
		return
	}

	successItem(c, bairro)
}

// ListByCidade handles GET /cities/:id/neighborhoods
//
//	@Summary		List neighborhoods by city
//	@Description	Returns a paginated list of neighborhoods that belong to the specified city.
//	@Tags			Neighborhoods
//	@Produce		json
//	@Param			id		path		int		true	"City ID"
//	@Param			page	query		int		false	"Page number (default: 1)"				minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.BairroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/cities/{id}/neighborhoods [get]
func (h *BairroHandler) ListByCidade(c *gin.Context) {
	cidadeID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}

	lang := parseLang(c)
	_, err := h.cidadeRepo.GetByID(c.Request.Context(), cidadeID, nameField(lang))
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "city not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to verify city")
		return
	}

	bairros, total, err := h.bairroRepo.ListByCidadeID(c.Request.Context(), cidadeID, offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve neighborhoods for city")
		return
	}

	successList(c, bairros, buildPagination(page, limit, total))
}

// Search handles GET /search/neighborhood?name=
//
//	@Summary		Search neighborhoods
//	@Description	Case-insensitive search on neighborhood name.
//	@Tags			Neighborhoods
//	@Produce		json
//	@Param			name	query		string	true	"Neighborhood name to search"
//	@Success		200	{object}	models.BairroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/search/neighborhood [get]
func (h *BairroHandler) Search(c *gin.Context) {
	nome := c.Query("name")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "name query parameter is required")
		return
	}

	bairros, err := h.bairroRepo.SearchByName(c.Request.Context(), nome)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to search neighborhoods")
		return
	}

	successSearch(c, bairros, len(bairros))
}

// ListByEstado handles GET /states/:id/neighborhoods
//
//	@Summary		List neighborhoods by state
//	@Description	Returns a paginated list of neighborhoods that belong to the specified state.
//	@Tags			Neighborhoods
//	@Produce		json
//	@Param			id		path		int		true	"State ID"
//	@Param			page	query		int		false	"Page number (default: 1)"				minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.BairroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/states/{id}/neighborhoods [get]
func (h *BairroHandler) ListByEstado(c *gin.Context) {
	estadoID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}

	lang := parseLang(c)
	_, err := h.estadoRepo.GetByID(c.Request.Context(), estadoID, nameField(lang))
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "state not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to verify state")
		return
	}

	bairros, total, err := h.bairroRepo.ListByEstadoID(c.Request.Context(), estadoID, offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve neighborhoods for state")
		return
	}

	successList(c, bairros, buildPagination(page, limit, total))
}
