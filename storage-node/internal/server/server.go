package server

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"cloudbin-shared/response"
	"cloudbin-storage-node/internal/config"
	"cloudbin-storage-node/internal/storage"
)

const maxBlobBytes = 20 << 20 // 20 MiB

func New(cfg config.Config) (*http.Server, error) {
	store, err := storage.New(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("init store: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		response.JSON(w, http.StatusOK, map[string]any{"status": "ok", "node_id": cfg.NodeID})
	})

	mux.HandleFunc("/objects/", func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/objects/")
		if key == "" {
			response.Error(w, http.StatusBadRequest, "object key is required")
			return
		}

		switch r.Method {
		case http.MethodPut:
			r.Body = http.MaxBytesReader(w, r.Body, maxBlobBytes)
			size, err := store.Put(key, r.Body)
			if err != nil {
				var maxBytesErr *http.MaxBytesError
				if errors.As(err, &maxBytesErr) {
					response.Error(w, http.StatusRequestEntityTooLarge, "blob exceeds maximum size of 20 MiB")
					return
				}
				response.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, map[string]any{"message": "stored", "size_bytes": size, "node_id": cfg.NodeID})
		case http.MethodGet:
			f, err := store.Get(key)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					response.Error(w, http.StatusNotFound, "object not found")
					return
				}
				response.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			defer f.Close()
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = io.Copy(w, f)
		case http.MethodDelete:
			err := store.Delete(key)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					response.Error(w, http.StatusNotFound, "object not found")
					return
				}
				response.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			response.JSON(w, http.StatusOK, map[string]any{"message": "deleted", "node_id": cfg.NodeID})
		default:
			response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}, nil
}
