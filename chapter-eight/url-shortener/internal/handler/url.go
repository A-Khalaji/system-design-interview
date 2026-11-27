package handler

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"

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
	return &URLHandler{service: urlService}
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "original_url is required"})
		return
	}

	request.OriginalURL = strings.TrimSpace(request.OriginalURL)
	parsedURL, err := url.ParseRequestURI(request.OriginalURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enter a valid http or https URL"})
		return
	}

	result, err := h.service.ShortenURL(c.Request.Context(), request.OriginalURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to shorten URL"})
		return
	}

	baseURL := strings.TrimRight(os.Getenv("APP_BASE_URL"), "/")
	if baseURL == "" {
		scheme := "http"
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			scheme = "https"
		}
		baseURL = scheme + "://" + c.Request.Host
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           result.ID,
		"original_url": result.OriginalURL,
		"short_code":   result.ShortCode,
		"short_url":    baseURL + "/" + result.ShortCode,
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
	if c.Request.Method != http.MethodGet {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	shortCode := c.Param("shortCode")
	if shortCode == "" {
		shortCode = strings.TrimPrefix(c.Request.URL.Path, "/")
	}
	if shortCode == "" || strings.Contains(shortCode, "/") {
		c.JSON(http.StatusNotFound, gin.H{"error": "short URL not found"})
		return
	}

	originalURL, err := h.service.GetOriginalURL(c.Request.Context(), shortCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "short URL not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve original URL"})
		return
	}

	c.Redirect(http.StatusFound, originalURL)
}
