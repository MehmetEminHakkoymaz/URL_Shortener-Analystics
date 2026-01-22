package handlers

import (
	"net/http"
	"url-shortener/internal/core/ports"

	"github.com/labstack/echo/v4"
)

type HTTPHandler struct {
	service ports.ShortenerService
}

func NewHTTPHandler(service ports.ShortenerService) *HTTPHandler {
	return &HTTPHandler{service: service}
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	ShortURL string `json:"short_url"`
}

func (h *HTTPHandler) Shorten(c echo.Context) error {
	var req shortenRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	code, err := h.service.Shorten(c.Request().Context(), req.URL)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, shortenResponse{
		ShortURL: "http://localhost:8080/" + code, // Domain should be configured
	})
}

func (h *HTTPHandler) Redirect(c echo.Context) error {
	code := c.Param("code")
	originalURL, err := h.service.Resolve(c.Request().Context(), code)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "URL not found"})
	}

	return c.Redirect(http.StatusMovedPermanently, originalURL)
}
