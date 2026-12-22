package superadmin

import (
	"errors"
	"net/http"

	"radioclub25/internal/domain"
	"radioclub25/internal/service/emisor"
	"radioclub25/internal/transport/httpserver/middleware"
	"radioclub25/internal/transport/httpserver/views"
)

const exeType = "application/vnd.microsoft.portable-executable"

// EmisorDownload descarga el .exe de la versión vigente (el que usa la
// actualización automática): GET /superadmin/emisor/download
func (h *Handler) EmisorDownload(w http.ResponseWriter, r *http.Request) {
	rel, f, err := h.Emisor.OpenLatest(r.Context())
	if errors.Is(err, domain.ErrNotFound) {
		views.Redirect(w, r, "/superadmin/emisor", "error", "Todavía no hay versiones publicadas: suba el club25-emisor.exe primero.")
		return
	}
	if err != nil {
		h.Views.Error(w, r, err)
		return
	}
	defer f.Close()
	views.Download(w, r, emisor.ReleaseFileName, exeType, rel.CreatedAt, f)
}

// EmisorInstallerDownload descarga el instalador vigente:
// GET /superadmin/emisor/installer/download
func (h *Handler) EmisorInstallerDownload(w http.ResponseWriter, r *http.Request) {
	in, f, err := h.Emisor.OpenInstaller(r.Context())
	if errors.Is(err, domain.ErrNotFound) {
		views.Redirect(w, r, "/superadmin/emisor", "error", "Todavía no hay instalador: súbalo primero.")
		return
	}
	if err != nil {
		h.Views.Error(w, r, err)
		return
	}
	defer f.Close()
	views.Download(w, r, emisor.InstallerFileName(in.Version), exeType, in.CreatedAt, f)
}

// EmisorInstallerUpload reemplaza el instalador: POST /superadmin/emisor/installer
// (multipart: installer_version, installer).
func (h *Handler) EmisorInstallerUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, emisor.MaxInstallerBytes+1<<20)
	fail := func(err error) {
		prov, _ := h.Emisor.Provider(r.Context())
		data, derr := h.emisorData(r, prov)
		if derr != nil {
			h.Views.Error(w, r, derr)
			return
		}
		h.formError(w, r, "superadmin/emisor", "Club25 Emisor", data, err)
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		fail(domain.Invalid("installer", "No se pudo recibir el archivo (¿pasa del tamaño máximo?)."))
		return
	}
	file, _, err := r.FormFile("installer")
	if err != nil {
		fail(domain.Invalid("installer", "Elija el archivo Club25Emisor-Instalador-<versión>.exe."))
		return
	}
	defer file.Close()
	in, err := h.Emisor.PublishInstaller(r.Context(), middleware.ActorFrom(r), r.FormValue("installer_version"), file)
	if err != nil {
		fail(err)
		return
	}
	views.Redirect(w, r, "/superadmin/emisor", "ok", "Instalador "+in.Version+" publicado: es lo que descargan los administradores.")
}
