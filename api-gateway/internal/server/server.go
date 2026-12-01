package server

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"cloudbin-api-gateway/internal/config"
	"cloudbin-shared/response"
)

func New(cfg config.Config) *http.Server {
	authProxy := mustProxy(cfg.AuthServiceURL)
	objectProxy := mustProxy(cfg.ObjectAPIURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthz)
	registerRoutes(mux, cfg, authProxy, objectProxy)

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      loggingMiddleware(stripIdentityHeaders(mux)),
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}

func mustProxy(rawURL string) *httputil.ReverseProxy {
	target, err := url.Parse(rawURL)
	if err != nil {
		log.Fatalf("invalid proxy target %q: %v", rawURL, err)
	}
	p := httputil.NewSingleHostReverseProxy(target)
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("proxy error: %s %s → %v", r.Method, r.URL.Path, err)
		response.Error(w, http.StatusBadGateway, "upstream service unavailable")
	}
	return p
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
