package app_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"radioclub25/internal/domain"
)

// Club25 Emisor se descarga desde Admin → Tokens y claves y desde el superadmin,
// para instalarlo en la PC de una ciudad nueva (el programa sigue pidiendo el token).
func TestEmisorDownloadFromPanels(t *testing.T) {
	e := newEnv(t)
	e.login("super@test.pe", "supersecreta")

	// Sin versiones: el panel lo dice y la descarga vuelve con un aviso.
	if _, body := e.get("/admin/emisor"); !strings.Contains(body, "Todavía no hay una versión publicada") {
		t.Fatal("sin versiones, Tokens y claves debe avisarlo")
	}
	for _, p := range []string{"/admin/emisor/download", "/superadmin/emisor/download"} {
		if code, _ := e.get(p); code != http.StatusSeeOther {
			t.Errorf("GET %s sin versiones = %d, quería 303", p, code)
		}
	}

	exe := bytes.Repeat([]byte{0x90}, 4096)
	copy(exe, "MZ")
	if _, err := e.app.Emisor.Publish(context.Background(), domain.Actor{Email: "super@test.pe"}, "1.5.0", "", bytes.NewReader(exe)); err != nil {
		t.Fatal(err)
	}
	if _, body := e.get("/admin/emisor"); !strings.Contains(body, `href="/admin/emisor/download"`) || !strings.Contains(body, "Club25 Emisor 1.5.0") {
		t.Fatal("Tokens y claves debe mostrar el enlace de descarga con la versión")
	}
	if _, body := e.get("/superadmin/emisor"); !strings.Contains(body, `href="/superadmin/emisor/download"`) {
		t.Fatal("el superadmin debe mostrar el enlace de descarga")
	}
	for _, p := range []string{"/admin/emisor/download", "/superadmin/emisor/download"} {
		res, err := e.client.Get(e.srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		var got bytes.Buffer
		_, _ = got.ReadFrom(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusOK || !bytes.Equal(got.Bytes(), exe) ||
			!strings.Contains(res.Header.Get("Content-Disposition"), "club25-emisor.exe") {
			t.Errorf("GET %s = %d, %d bytes, %q", p, res.StatusCode, got.Len(), res.Header.Get("Content-Disposition"))
		}
	}

	// Con instalador (programa + ffmpeg), Admin descarga el instalador; el superadmin lo sube por el formulario.
	setup := bytes.Repeat([]byte{0x41}, 8192)
	copy(setup, "MZ")
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	_ = mw.WriteField("csrf_token", e.csrf())
	_ = mw.WriteField("installer_version", "1.4.0")
	fw, _ := mw.CreateFormFile("installer", "Club25Emisor-Instalador-1.4.0.exe")
	_, _ = fw.Write(setup)
	_ = mw.Close()
	res, err := e.client.Post(e.srv.URL+"/superadmin/emisor/installer", mw.FormDataContentType(), &mp)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("subir instalador = %d", res.StatusCode)
	}
	if _, body := e.get("/admin/emisor"); !strings.Contains(body, "Descargar el instalador de Club25 Emisor 1.4.0") || !strings.Contains(body, e.app.Cfg.BaseURL) {
		t.Fatal("Descargar Club25 Emisor debe ofrecer el instalador")
	}
	if _, body := e.get("/admin/access"); !strings.Contains(body, `href="/admin/emisor/download"`) {
		t.Fatal("Tokens y claves debe ofrecer el instalador")
	}
	if _, body := e.get("/superadmin/emisor"); !strings.Contains(body, `href="/superadmin/emisor/installer/download"`) {
		t.Fatal("el superadmin debe mostrar el instalador vigente")
	}
	for p, want := range map[string][]byte{"/admin/emisor/download": setup, "/superadmin/emisor/installer/download": setup,
		"/superadmin/emisor/download": exe} {
		res, err := e.client.Get(e.srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		var got bytes.Buffer
		_, _ = got.ReadFrom(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusOK || !bytes.Equal(got.Bytes(), want) {
			t.Errorf("GET %s = %d, %d bytes", p, res.StatusCode, got.Len())
		}
		if bytes.Equal(want, setup) && !strings.Contains(res.Header.Get("Content-Disposition"), "Club25Emisor-Instalador-1.4.0.exe") {
			t.Errorf("GET %s: nombre %q", p, res.Header.Get("Content-Disposition"))
		}
	}

	// Un editor no lo descarga (no ve los tokens).
	if code, _ := e.post("/admin/users", url.Values{"name": {"Ed"}, "email": {"ed@test.pe"}, "role": {"editor"},
		"password": {"editor123"}, "active": {"on"}}); code != http.StatusSeeOther {
		t.Fatalf("crear editor = %d", code)
	}
	ed := newClientSameServer(e)
	ed.login("ed@test.pe", "editor123")
	for _, p := range []string{"/admin/emisor", "/admin/emisor/download", "/superadmin/emisor/download", "/superadmin/emisor/installer/download"} {
		if code, _ := ed.get(p); code != http.StatusForbidden {
			t.Errorf("editor → %s = %d, quería 403", p, code)
		}
	}
}
