package app_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// La web se puede instalar como app (PWA) sin Google Play: manifest válido con
// iconos reales, service worker en la raíz y botón visible.
func TestPWAInstallable(t *testing.T) {
	e := newEnv(t)

	_, home := e.get("/")
	for _, want := range []string{`rel="manifest"`, "data-pwa-install", "Instalar app", "/static/js/pwa.js"} {
		if !strings.Contains(home, want) {
			t.Errorf("la portada no tiene %q", want)
		}
	}

	code, body := e.get("/manifest.webmanifest")
	var m struct {
		Name, Display string
		Start         string `json:"start_url"`
		Icons         []struct {
			Src, Sizes, Purpose string
		}
	}
	if err := json.Unmarshal([]byte(body), &m); code != http.StatusOK || err != nil {
		t.Fatalf("manifest = %d %v: %s", code, err, body)
	}
	if m.Name == "" || m.Display != "standalone" || m.Start != "/" || len(m.Icons) < 3 {
		t.Fatalf("manifest incompleto: %+v", m)
	}
	for _, ic := range m.Icons {
		if code, _ := e.get(ic.Src); code != http.StatusOK {
			t.Errorf("icono %s = %d", ic.Src, code)
		}
	}

	res, err := e.client.Get(e.srv.URL + "/sw.js")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("Content-Type"), "javascript") ||
		res.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("sw.js = %d %v", res.StatusCode, res.Header)
	}
}
