// Package handlers contains Gin HTTP handlers and shared response helpers.
package handlers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Pagination holds computed pagination metadata returned in every list response.
type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// successList writes a 200 JSON response for paginated list endpoints.
func successList(c *gin.Context, data any, p Pagination) {
	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"data":       data,
		"pagination": p,
	})
}

// successItem writes a 200 JSON response for single-resource endpoints.
func successItem(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

// successSearch writes a 200 JSON response for search endpoints.
// count is the number of results returned.
func successSearch(c *gin.Context, data any, count int) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   count,
		"data":    data,
	})
}

// respondError writes a JSON error response with the given HTTP status code.
func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   message,
	})
}

// parsePagination extracts and validates ?page and ?limit query parameters.
// Defaults: page=1, limit=20. Hard cap on limit: 100.
func parsePagination(c *gin.Context) (page, limit, offset int, ok bool) {
	page = 1
	limit = 20

	if p := c.Query("page"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 {
			respondError(c, http.StatusBadRequest, "page must be a positive integer")
			return 0, 0, 0, false
		}
		page = n
	}

	if l := c.Query("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 1 {
			respondError(c, http.StatusBadRequest, "limit must be a positive integer")
			return 0, 0, 0, false
		}
		if n > 100 {
			n = 100
		}
		limit = n
	}

	offset = (page - 1) * limit
	return page, limit, offset, true
}

// parseID extracts and validates a numeric :id path parameter.
func parseID(c *gin.Context) (int, bool) {
	raw := c.Param("id")
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 {
		respondError(c, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

// parseLang extracts the ?lang query parameter.
// Returns "pt" or "en"; defaults to "pt" for any other value.
func parseLang(c *gin.Context) string {
	lang := c.DefaultQuery("lang", "pt")
	if lang != "en" {
		return "pt"
	}
	return "en"
}

// nameField returns the SQL column name for the country name based on the requested language.
func nameField(lang string) string {
	if lang == "en" {
		return "nome_en"
	}
	return "nome_pt"
}

// buildPagination computes a Pagination struct from the raw values.
func buildPagination(page, limit, total int) Pagination {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	return Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}
