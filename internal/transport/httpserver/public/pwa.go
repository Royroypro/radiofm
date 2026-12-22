package public

import (
	"encoding/json"
	"io/fs"
	"net/http"
)

// Manifest describe la app instalable (PWA): GET /manifest.webmanifest
// Toma nombre, eslogan y colores de Admin → Marca e identidad.
func (h *Handler) Manifest(w http.ResponseWriter, r *http.Request) {
	s, err := h.Settings.Get(r.Context())
	if err != nil {
		h.Log.Error("manifest de la app", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	icon := func(src, size, purpose string) map[string]string {
		return map[string]string{"src": src, "sizes": size, "type": "image/png", "purpose": purpose}
	}
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id": "/", "name": s.SiteName, "short_name": s.SiteName, "description": s.Slogan, "lang": "es",
		"start_url": "/", "scope": "/", "display": "standalone", "orientation": "any",
		"background_color": s.ColorNavy, "theme_color": s.ColorNavy, "categories": []string{"music", "entertainment"},
		"icons": []map[string]string{
			icon("/static/img/pwa/icon-192.png", "192x192", "any"),
			icon("/static/img/pwa/icon-512.png", "512x512", "any"),
			icon("/static/img/pwa/maskable-512.png", "512x512", "maskable"),
		},
	})
}

// ServiceWorker sirve /sw.js desde la raíz (así controla todo el sitio) y sin
// caché, para que una versión nueva llegue enseguida.
func (h *Handler) ServiceWorker(static fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		b, err := fs.ReadFile(static, "js/sw.js")
		if err != nil {
			h.Log.Error("service worker", "err", err)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	}
}
