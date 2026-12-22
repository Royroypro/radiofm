package admin

import (
	"errors"
	"net/http"

	"radioclub25/internal/domain"
	"radioclub25/internal/service/emisor"
	"radioclub25/internal/transport/httpserver/views"
)

// exeType es el tipo de contenido de los .exe de Windows.
const exeType = "application/vnd.microsoft.portable-executable"

// EmisorPage muestra la descarga del programa y los pasos: GET /admin/emisor (solo admin).
func (h *Handler) EmisorPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.emisorDownloadData(r)
	if err != nil {
		h.Views.Error(w, r, err)
		return
	}
	h.Views.Render(w, r, http.StatusOK, "admin/emisor", "Descargar Club25 Emisor", data)
}

// emisorDownloadData son los datos de partials/emisor.html.
func (h *Handler) emisorDownloadData(r *http.Request) (map[string]any, error) {
	latest, err := h.Emisor.Latest(r.Context())
	if err != nil {
		return nil, err
	}
	inst, err := h.Emisor.Installer(r.Context())
	if err != nil {
		return nil, err
	}
	return map[string]any{"Emisor": latest, "Installer": inst, "PanelURL": h.Cfg.BaseURL}, nil
}

// EmisorDownload descarga Club25 Emisor para instalarlo en la PC de una ciudad
// nueva: GET /admin/emisor/download (solo admin). Entrega el instalador (programa
// + ffmpeg + accesos directos) y, si el superadmin todavía no subió uno, el .exe
// de la versión vigente. El programa sigue bloqueado hasta que se le pega el
// token de esa frecuencia.
func (h *Handler) EmisorDownload(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	in, f, err := h.Emisor.OpenInstaller(ctx)
	if err == nil {
		defer f.Close()
		views.Download(w, r, emisor.InstallerFileName(in.Version), exeType, in.CreatedAt, f)
		return
	}
	if !errors.Is(err, domain.ErrNotFound) {
		h.Views.Error(w, r, err)
		return
	}
	rel, f, err := h.Emisor.OpenLatest(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		views.Redirect(w, r, "/admin/emisor", "error", "Todavía no hay una versión de Club25 Emisor publicada: pídasela al proveedor.")
		return
	}
	if err != nil {
		h.Views.Error(w, r, err)
		return
	}
	defer f.Close()
	views.Download(w, r, emisor.ReleaseFileName, exeType, rel.CreatedAt, f)
}
