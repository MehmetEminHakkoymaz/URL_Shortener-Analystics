package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"url-shortener/internal/core/domain"

	"github.com/labstack/echo/v4"
)

// fakeService knows one link, "abc123".
type fakeService struct{}

func (fakeService) Shorten(_ context.Context, originalURL string) (string, error) {
	if originalURL == "" {
		return "", domain.ErrInvalidURL
	}
	return "abc123", nil
}

func (fakeService) Resolve(_ context.Context, code string) (string, error) {
	switch code {
	case "abc123":
		return "https://example.com", nil
	case "broken":
		return "", errors.New("password authentication failed for user postgres")
	}
	return "", domain.ErrNotFound
}

func (fakeService) Stats(_ context.Context, code string) (*domain.URL, error) {
	if code != "abc123" {
		return nil, domain.ErrNotFound
	}
	return &domain.URL{ID: code, OriginalURL: "https://example.com", Visits: 7}, nil
}

func (fakeService) Wait() {}

func TestRoutes(t *testing.T) {
	h := NewHTTPHandler(fakeService{}, "https://sho.rt/")
	e := echo.New()
	e.POST("/shorten", h.Shorten)
	e.GET("/stats/:code", h.Stats)
	e.GET("/:code", h.Redirect)

	tests := []struct {
		name, method, path, body string
		status                   int
		want                     string // Part of the response body
	}{
		{"shorten", "POST", "/shorten", `{"url":"https://example.com"}`, http.StatusCreated, `"short_url":"https://sho.rt/abc123"`},
		{"shorten an invalid URL", "POST", "/shorten", `{"url":""}`, http.StatusBadRequest, "http or https"},
		{"shorten broken JSON", "POST", "/shorten", `{"url":`, http.StatusBadRequest, "Invalid request"},
		{"stats", "GET", "/stats/abc123", "", http.StatusOK, `"visits":7`},
		{"stats of an unknown code", "GET", "/stats/nope", "", http.StatusNotFound, "URL not found"},
		{"redirect an unknown code", "GET", "/nope", "", http.StatusNotFound, "URL not found"},
		{"unexpected error", "GET", "/broken", "", http.StatusInternalServerError, `{"error":"Internal server error"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("got %d %s, want %d with %s", rec.Code, rec.Body, tt.status, tt.want)
			}
		})
	}

	t.Run("redirect is temporary", func(t *testing.T) {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest("GET", "/abc123", nil))
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://example.com" {
			t.Errorf("got %d to %q", rec.Code, rec.Header().Get("Location"))
		}
	})
}
