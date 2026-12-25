package service

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

// ClipServerAddr is the loopback address used by the browser clipping
// extension.
const ClipServerAddr = "127.0.0.1:4777"

// StartClipServer starts a small localhost-only HTTP endpoint used by the
// browser extension to drop clipped pages into the drafts folder. It is
// best-effort; if the port is already taken the app continues normally.
func StartClipServer(core *Core) {
	posts := NewPostService(core)
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		writeClipJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	mux.HandleFunc("/clip", func(w http.ResponseWriter, r *http.Request) {
		setClipCORS(w, r)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			writeClipJSON(w, http.StatusMethodNotAllowed, map[string]string{"code": "clip.method", "message": "POST only"})
			return
		}
		if r.Header.Get("X-InkDesk-Clip") != "1" {
			writeClipJSON(w, http.StatusForbidden, map[string]string{"code": "clip.header", "message": "missing X-InkDesk-Clip header"})
			return
		}
		var req struct {
			URL   string `json:"url"`
			Title string `json:"title"`
			HTML  string `json:"html"`
		}
		body := http.MaxBytesReader(w, r.Body, 8<<20)
		if err := json.NewDecoder(body).Decode(&req); err != nil {
			writeClipJSON(w, http.StatusBadRequest, map[string]string{"code": "clip.body", "message": "invalid JSON"})
			return
		}
		if strings.TrimSpace(req.HTML) == "" {
			writeClipJSON(w, http.StatusBadRequest, map[string]string{"code": "clip.body", "message": "html is empty"})
			return
		}
		detail, err := posts.ClipHTML(req.URL, req.Title, req.HTML)
		if err != nil {
			status := http.StatusBadRequest
			if se, ok := err.(*Error); ok {
				if se.Code == "site.none" {
					status = http.StatusConflict
				}
				writeClipJSON(w, status, map[string]string{"code": se.Code, "message": se.Message, "hint": se.Hint})
				return
			}
			writeClipJSON(w, status, map[string]string{"code": "clip.failed", "message": err.Error()})
			return
		}
		writeClipJSON(w, http.StatusOK, map[string]any{"ok": true, "path": detail.Path, "title": detail.Title})
	})
	srv := &http.Server{
		Addr:              ClipServerAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("clip server: %v", err)
		}
	}()
}

func setClipCORS(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if strings.HasPrefix(origin, "chrome-extension://") || strings.HasPrefix(origin, "moz-extension://") || origin == "" {
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-InkDesk-Clip")
		w.Header().Set("Access-Control-Max-Age", "600")
	}
}

func writeClipJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
