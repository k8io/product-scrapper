package httptransport

import "net/http"

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/proxies/acquire", h.Next)
	mux.HandleFunc("POST /api/proxies/report", h.Report)
	mux.HandleFunc("GET /healthz", h.Health)

	return mux
}
