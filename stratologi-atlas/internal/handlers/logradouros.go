package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/repository"
)

// LogradouroHandler holds dependencies for all /streets endpoints.
type LogradouroHandler struct {
	logradouroRepo *repository.LogradouroRepository
	bairroRepo     *repository.BairroRepository
	cidadeRepo     *repository.CidadeRepository
}

// NewLogradouroHandler creates a new LogradouroHandler.
func NewLogradouroHandler(
	logradouroRepo *repository.LogradouroRepository,
	bairroRepo *repository.BairroRepository,
	cidadeRepo *repository.CidadeRepository,
) *LogradouroHandler {
	return &LogradouroHandler{
		logradouroRepo: logradouroRepo,
		bairroRepo:     bairroRepo,
		cidadeRepo:     cidadeRepo,
	}
}

// List handles GET /streets
//
//	@Summary		List streets
//	@Description	Returns a paginated list of all streets (Brazil only).
//	@Tags			Streets
//	@Produce		json
//	@Param			page	query		int		false	"Page number (default: 1)"				minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.LogradouroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/streets [get]
func (h *LogradouroHandler) List(c *gin.Context) {
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}

	logradouros, total, err := h.logradouroRepo.ListAll(c.Request.Context(), offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve streets")
		return
	}

	successList(c, logradouros, buildPagination(page, limit, total))
}

// GetByID handles GET /streets/:id
//
//	@Summary		Get street by ID
//	@Description	Returns a single street record identified by its numeric ID.
//	@Tags			Streets
//	@Produce		json
//	@Param			id	path		int	true	"Street ID"
//	@Success		200	{object}	models.LogradouroItemResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/streets/{id} [get]
func (h *LogradouroHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	logradouro, err := h.logradouroRepo.GetByID(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "street not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve street")
		return
	}

	successItem(c, logradouro)
}

// ListByBairro handles GET /neighborhoods/:id/streets
//
//	@Summary		List streets by neighborhood
//	@Description	Returns a paginated list of streets that belong to the specified neighborhood.
//	@Tags			Streets
//	@Produce		json
//	@Param			id		path		int		true	"Neighborhood ID"
//	@Param			page	query		int		false	"Page number (default: 1)"				minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.LogradouroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/neighborhoods/{id}/streets [get]
func (h *LogradouroHandler) ListByBairro(c *gin.Context) {
	bairroID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}

	_, err := h.bairroRepo.GetByID(c.Request.Context(), bairroID)
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "neighborhood not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to verify neighborhood")
		return
	}

	logradouros, total, err := h.logradouroRepo.ListByBairroID(c.Request.Context(), bairroID, offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve streets for neighborhood")
		return
	}

	successList(c, logradouros, buildPagination(page, limit, total))
}

// Search handles GET /search/street?name=
//
//	@Summary		Search streets
//	@Description	Case-insensitive search on street name.
//	@Tags			Streets
//	@Produce		json
//	@Param			name	query		string	true	"Street name to search"
//	@Success		200	{object}	models.LogradouroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/search/street [get]
func (h *LogradouroHandler) Search(c *gin.Context) {
	nome := c.Query("name")
	if nome == "" {
		respondError(c, http.StatusBadRequest, "name query parameter is required")
		return
	}

	logradouros, err := h.logradouroRepo.SearchByName(c.Request.Context(), nome)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to search streets")
		return
	}

	successSearch(c, logradouros, len(logradouros))
}

// ListByCidade handles GET /cities/:id/streets
//
//	@Summary		List streets by city
//	@Description	Returns a paginated list of streets that belong to the specified city.
//	@Tags			Streets
//	@Produce		json
//	@Param			id		path		int		true	"City ID"
//	@Param			page	query		int		false	"Page number (default: 1)"				minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.LogradouroListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/cities/{id}/streets [get]
func (h *LogradouroHandler) ListByCidade(c *gin.Context) {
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

	logradouros, total, err := h.logradouroRepo.ListByCidadeID(c.Request.Context(), cidadeID, offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve streets for city")
		return
	}

	successList(c, logradouros, buildPagination(page, limit, total))
}
