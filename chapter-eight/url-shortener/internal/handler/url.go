
package handler

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"url-shortener/internal/service"
)

type URLHandler struct {
	service *service.URLService
}

type ShortenURLRequest struct {
	OriginalURL string `json:"original_url" binding:"required"`
}

func NewURLHandler(urlService *service.URLService) *URLHandler {
	return &URLHandler{
		service: urlService,
	}
}

// ShortenURL godoc
// @Summary Shorten a URL
// @Description Generate a short URL from an original URL
// @Tags URLs
// @Accept json
// @Produce json
// @Param request body ShortenURLRequest true "Original URL"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /shorten [post]
func (h *URLHandler) ShortenURL(c *gin.Context) {
	var request ShortenURLRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "original_url is required",
		})
		return
	}

	// Validate the original URL.
	parsedURL, err := url.ParseRequestURI(request.OriginalURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid URL",
		})
		return
	}

	// Shorten the URL through the service.
	result, err := h.service.ShortenURL(c.Request.Context(), request.OriginalURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to shorten URL",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           result.ID,
		"original_url": result.OriginalURL,
		"short_code":   result.ShortCode,
		"short_url":    "http://localhost:8080/" + result.ShortCode,
	})
}

// RedirectURL godoc
// @Summary Redirect to original URL
// @Description Redirect using a short code
// @Tags URLs
// @Produce json
// @Param shortCode path string true "Short code"
// @Success 302
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /{shortCode} [get]
func (h *URLHandler) RedirectURL(c *gin.Context) {
	shortCode := c.Param("shortCode")

	originalURL, err := h.service.GetOriginalURL(c.Request.Context(), shortCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "short URL not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve original URL",
		})
		return
	}

	c.Redirect(http.StatusFound, originalURL)
}
