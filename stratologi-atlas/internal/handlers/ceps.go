package handlers

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/stratologi/atlas/internal/repository"
)

var reCEP = regexp.MustCompile(`^\d{8}$`)

// CEPHandler holds dependencies for all /postal-codes endpoints.
type CEPHandler struct {
	cepRepo    *repository.CEPRepository
	bairroRepo *repository.BairroRepository
	cidadeRepo *repository.CidadeRepository
}

// NewCEPHandler creates a new CEPHandler.
func NewCEPHandler(
	cepRepo *repository.CEPRepository,
	bairroRepo *repository.BairroRepository,
	cidadeRepo *repository.CidadeRepository,
) *CEPHandler {
	return &CEPHandler{
		cepRepo:    cepRepo,
		bairroRepo: bairroRepo,
		cidadeRepo: cidadeRepo,
	}
}

// GetByCEP handles GET /postal-codes/:cep
// Accepts the 8-digit code with or without hyphen (01310-100 or 01310100).
//
//	@Summary		Get postal code
//	@Description	Returns the full address information associated with a Brazilian postal code (CEP). Accepts 8 digits with or without hyphen.
//	@Tags			Postal Codes
//	@Produce		json
//	@Param			cep	path		string	true	"8-digit CEP (e.g. 01310100 or 01310-100)"
//	@Success		200	{object}	models.CEPItemResponse
//	@Failure		400	{object}	models.ErrorResponse	"Invalid CEP format"
//	@Failure		404	{object}	models.ErrorResponse	"CEP not found"
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/postal-codes/{cep} [get]
func (h *CEPHandler) GetByCEP(c *gin.Context) {
	raw := c.Param("cep")

	// Strip hyphen if present (01310-100 → 01310100)
	if len(raw) == 9 && raw[5] == '-' {
		raw = raw[:5] + raw[6:]
	}

	if !reCEP.MatchString(raw) {
		respondError(c, http.StatusBadRequest, "cep must be 8 digits (e.g. 01310100 or 01310-100)")
		return
	}

	cep, err := h.cepRepo.GetByCEP(c.Request.Context(), raw)
	if errors.Is(err, repository.ErrNotFound) {
		respondError(c, http.StatusNotFound, "postal code not found")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve postal code")
		return
	}

	successItem(c, cep)
}

// ListByCidade handles GET /cities/:id/postal-codes
//
//	@Summary		List postal codes by city
//	@Description	Returns a paginated list of CEPs that belong to the specified city.
//	@Tags			Postal Codes
//	@Produce		json
//	@Param			id		path		int		true	"City ID"
//	@Param			page	query		int		false	"Page number (default: 1)"				minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.CEPListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/cities/{id}/postal-codes [get]
func (h *CEPHandler) ListByCidade(c *gin.Context) {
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

	ceps, total, err := h.cepRepo.ListByCidadeID(c.Request.Context(), cidadeID, offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve postal codes for city")
		return
	}

	successList(c, ceps, buildPagination(page, limit, total))
}

// ListByBairro handles GET /neighborhoods/:id/postal-codes
//
//	@Summary		List postal codes by neighborhood
//	@Description	Returns a paginated list of CEPs that belong to the specified neighborhood.
//	@Tags			Postal Codes
//	@Produce		json
//	@Param			id		path		int		true	"Neighborhood ID"
//	@Param			page	query		int		false	"Page number (default: 1)"				minimum(1)
//	@Param			limit	query		int		false	"Items per page (default: 20, max: 100)"	minimum(1)	maximum(100)
//	@Success		200	{object}	models.CEPListResponse
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/neighborhoods/{id}/postal-codes [get]
func (h *CEPHandler) ListByBairro(c *gin.Context) {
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

	ceps, total, err := h.cepRepo.ListByBairroID(c.Request.Context(), bairroID, offset, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to retrieve postal codes for neighborhood")
		return
	}

	successList(c, ceps, buildPagination(page, limit, total))
}
