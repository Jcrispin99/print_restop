package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"local_printer/internal/model"
	"local_printer/internal/service"
)

type Server struct {
	printService     *service.PrintService
	logger           *slog.Logger
	bridgeAPIKey     string
	allowedOrigins   map[string]struct{}
	allowedWildcards []string // suffix patterns like ".saas_restop.test"
}

func NewServer(printService *service.PrintService, logger *slog.Logger, bridgeAPIKey string, allowedOrigins []string) *Server {
	originSet := make(map[string]struct{})
	var wildcards []string

	for _, raw := range allowedOrigins {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		// Wildcard entry like "*.saas_restop.test" or "*.ikoodev.com"
		if strings.HasPrefix(entry, "*.") {
			// Store the suffix to match against, e.g. ".saas_restop.test"
			wildcards = append(wildcards, entry[1:]) // strip the leading "*"
		} else {
			originSet[entry] = struct{}{}
		}
	}

	return &Server{
		printService:     printService,
		logger:           logger,
		bridgeAPIKey:     bridgeAPIKey,
		allowedOrigins:   originSet,
		allowedWildcards: wildcards,
	}
}

// isOriginAllowed checks exact and wildcard subdomain matches.
func (s *Server) isOriginAllowed(origin string) bool {
	if _, ok := s.allowedOrigins[origin]; ok {
		return true
	}
	// Parse the host part only (strip scheme)
	host := origin
	if idx := strings.Index(origin, "://"); idx >= 0 {
		host = origin[idx+3:]
	}
	// Remove port if present
	if colonIdx := strings.LastIndex(host, ":"); colonIdx >= 0 {
		host = host[:colonIdx]
	}
	for _, suffix := range s.allowedWildcards {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /local-print", s.handleLocalPrint)
	return s.withMiddleware(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleLocalPrint(w http.ResponseWriter, r *http.Request) {
	var req model.LocalPrintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.LocalPrintResponse{
			Success: false,
			Results: []model.PrinterResult{{Status: "failed", Error: "invalid json body"}},
		})
		return
	}

	resp, code := s.printService.ProcessLocalPrint(r.Context(), req)
	writeJSON(w, code, resp)
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			if s.isOriginAllowed(origin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
					w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Bridge-Key, Accept")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			}
			// Preflight: respond AFTER headers are set
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		if r.URL.Path != "/health" {
			provided := strings.TrimSpace(r.Header.Get("X-Bridge-Key"))
			if provided == "" || provided != s.bridgeAPIKey {
				writeJSON(w, http.StatusUnauthorized, map[string]any{
					"success": false,
					"error":   "unauthorized",
				})
				return
			}
		}

		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Info("http_request",
			"event", "http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}
