package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/k8io/proxy-scraper/internal/proxy"
)

type Handler struct {
	pool *proxy.Pool
}

func NewHandler(pool *proxy.Pool) *Handler {
	return &Handler{
		pool: pool,
	}
}

type nextResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type reportRequest struct {
	ProxyID string `json:"proxy_id"`
	Reason  string `json:"reason"`
}

// Next returns the next available proxy, or 503 if there is none
func (h *Handler) Next(w http.ResponseWriter, r *http.Request) {
	item, err := h.pool.Next()

	if errors.Is(err, proxy.ErrNoAvailableProxy) {
		writeError(w, http.StatusServiceUnavailable, "NO_AVAILABLE_PROXIES", "No proxies are currently available")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to acquire proxy")
		return
	}

	writeJSON(w, http.StatusOK, nextResponse{
		ID:  item.ID,
		URL: item.Address,
	})
}

// Report puts the proxy into cooldown. It returns 204 on success, 400
// for a bad request body and 404 if the proxy ID is unknown.
func (h *Handler) Report(w http.ResponseWriter, r *http.Request) {
	// Limit the body size. A valid request is much smaller than 4 KiB
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)

	var req reportRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if strings.TrimSpace(req.ProxyID) == "" || strings.TrimSpace(req.Reason) == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "proxy_id and reason are required")
		return
	}

	err := h.pool.ReportFailure(req.ProxyID)

	if errors.Is(err, proxy.ErrProxyNotFound) {
		writeError(w, http.StatusNotFound, "PROXY_NOT_FOUND", "Proxy not found")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to report proxy failure")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
