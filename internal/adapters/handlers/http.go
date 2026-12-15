package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	linksCreated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "shortener_links_created_total",
		Help: "Number of short links created.",
	})
	redirects = promauto.NewCounter(prometheus.CounterOpts{
		Name: "shortener_redirects_total",
		Help: "Number of redirects served.",
	})
)

type HTTPHandler struct {
	service ports.ShortenerService
	baseURL string
}

// NewHTTPHandler takes the public address of the service, which is the start of every short link.
func NewHTTPHandler(service ports.ShortenerService, baseURL string) *HTTPHandler {
	return &HTTPHandler{service: service, baseURL: strings.TrimRight(baseURL, "/")}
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
		return errorJSON(c, http.StatusBadRequest, "Invalid request")
	}

	code, err := h.service.Shorten(c.Request().Context(), req.URL)
	if err != nil {
		return h.fail(c, err)
	}

	linksCreated.Inc()
	return c.JSON(http.StatusCreated, shortenResponse{ShortURL: h.baseURL + "/" + code})
}

func (h *HTTPHandler) Redirect(c echo.Context) error {
	originalURL, err := h.service.Resolve(c.Request().Context(), c.Param("code"))
	if err != nil {
		return h.fail(c, err)
	}

	redirects.Inc()
	// 302, not 301: browsers cache a 301, and later visits would not reach the counter.
	return c.Redirect(http.StatusFound, originalURL)
}

func (h *HTTPHandler) Stats(c echo.Context) error {
	url, err := h.service.Stats(c.Request().Context(), c.Param("code"))
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(http.StatusOK, url)
}

// fail maps an error to a response. The details of an unexpected error go to the log, not to the client.
func (h *HTTPHandler) fail(c echo.Context, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidURL):
		return errorJSON(c, http.StatusBadRequest, "The URL must be a valid http or https address of at most 2048 characters")
	case errors.Is(err, domain.ErrNotFound):
		return errorJSON(c, http.StatusNotFound, "URL not found")
	default:
		slog.Error("request failed", "path", c.Path(), "error", err)
		return errorJSON(c, http.StatusInternalServerError, "Internal server error")
	}
}

func errorJSON(c echo.Context, status int, message string) error {
	return c.JSON(status, map[string]string{"error": message})
}
