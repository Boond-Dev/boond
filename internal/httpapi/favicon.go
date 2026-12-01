package httpapi

import (
	"bytes"
	_ "embed"
	"net/http"
	"time"
)

//go:embed favicon.ico
var boondFaviconICO []byte

//go:embed favicon.svg
var boondFaviconSVG []byte

func (s *Server) boondFavicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/x-icon")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "favicon.ico", time.Time{}, bytes.NewReader(boondFaviconICO))
}

func (s *Server) boondFaviconSVG(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	http.ServeContent(w, r, "favicon.svg", time.Time{}, bytes.NewReader(boondFaviconSVG))
}
