package puente

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"radioclub25/emisor/internal/jazlerfind"
)

const song = `<?xml version="1.0"?><Schedule System="Jazler"><Event status="happening" eventType="song"><Song title="Motor y motivo"><Artist name="Grupo 5"></Artist></Song></Event></Schedule>`

func TestServer(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "NowOnAir.xml")
	found := ""
	s := &Server{Port: DefaultPort, Version: "1.0.0", Find: func() (string, error) {
		if found == "" {
			return "", jazlerfind.ErrNotFound
		}
		return found, nil
	}}
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	get := func(path, etag string) (*http.Response, string) {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+path, nil)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res, string(b)
	}

	// Sin Jazler: 503 y el estado lo explica.
	if res, _ := get("/nowonair.xml", ""); res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("sin archivo = %d", res.StatusCode)
	}
	if _, body := get("/estado", ""); !strings.Contains(body, "No se encontró") {
		t.Fatalf("estado sin archivo = %s", body)
	}

	// Con Jazler: el archivo tal cual, con ETag y 304 si no cambió.
	if err := os.WriteFile(file, []byte(song), 0o644); err != nil {
		t.Fatal(err)
	}
	found = file
	res, body := get("/nowonair.xml", "")
	if res.StatusCode != http.StatusOK || body != song || res.Header.Get("ETag") == "" {
		t.Fatalf("archivo = %d %q", res.StatusCode, body)
	}
	if res2, _ := get("/nowonair.xml", res.Header.Get("ETag")); res2.StatusCode != http.StatusNotModified {
		t.Fatalf("sin cambios = %d", res2.StatusCode)
	}
	var e Estado
	_, body = get("/estado", "")
	if err := json.Unmarshal([]byte(body), &e); err != nil || !e.EsCancion || e.Sonando != "Grupo 5 - Motor y motivo" || e.Archivo != file {
		t.Fatalf("estado = %s", body)
	}
	if _, page := get("/", ""); !strings.Contains(page, "Grupo 5 - Motor y motivo") || !strings.Contains(page, "Puente Jazler") {
		t.Fatal("la página de estado debe mostrar lo que suena")
	}

	// Carpeta renombrada: se vuelve a buscar.
	moved := filepath.Join(t.TempDir(), "NowOnAir.xml")
	if err := os.Rename(file, moved); err != nil {
		t.Fatal(err)
	}
	found = moved
	if res, body := get("/nowonair.xml", ""); res.StatusCode != http.StatusOK || body != song || res.Header.Get("X-Archivo") != moved {
		t.Fatalf("tras renombrar = %d %s", res.StatusCode, res.Header.Get("X-Archivo"))
	}
}

func TestNormalizeURL(t *testing.T) {
	for in, want := range map[string]string{
		"192.168.1.20":              "http://192.168.1.20:8765",
		"http://pc-jazler:9000/":    "http://pc-jazler:9000",
		" PC-JAZLER ":               "http://PC-JAZLER:8765",
		"http://10.0.0.5:8765/esto": "http://10.0.0.5:8765",
	} {
		if got, err := NormalizeURL(in); err != nil || got != want {
			t.Errorf("NormalizeURL(%q) = %q, %v; quería %q", in, got, err, want)
		}
	}
	if _, err := NormalizeURL(""); err == nil {
		t.Error("vacía debe dar error")
	}
}

func TestFetch(t *testing.T) {
	file := filepath.Join(t.TempDir(), "NowOnAir.xml")
	if err := os.WriteFile(file, []byte(song), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer((&Server{Fixed: file}).Handler())
	defer srv.Close()
	ctx := t.Context()
	data, tag, nm, err := Fetch(ctx, srv.URL, "")
	if err != nil || nm || string(data) != song || tag == "" {
		t.Fatalf("Fetch = %q %q %v %v", data, tag, nm, err)
	}
	if _, _, nm, err := Fetch(ctx, srv.URL, tag); err != nil || !nm {
		t.Fatalf("sin cambios: %v %v", nm, err)
	}
	if _, _, _, err := Fetch(ctx, "http://127.0.0.1:1", ""); err == nil || !strings.Contains(err.Error(), "No se pudo conectar") {
		t.Fatalf("puente apagado: %v", err)
	}
	_ = os.Remove(file)
	if _, _, _, err := Fetch(ctx, srv.URL, ""); err == nil || !strings.Contains(err.Error(), "Puente Jazler:") {
		t.Fatalf("sin archivo: %v", err)
	}
}
