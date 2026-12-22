package app_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"radioclub25/internal/domain"
	"radioclub25/internal/platform/icecast"
)

// Streams muestra el montaje y el estado de cada frecuencia, y avisa cuando una PC
// pisa la señal de otra ciudad (montaje ajeno o dos TV a la vez).
func TestStreamsPerFrequencyAndConflicts(t *testing.T) {
	e := newEnv(t)
	e.radio.Mounts = map[string]icecast.MountStatus{"/radio-barranca": {Online: true, Listeners: 4, Title: "Barranca - Tema"}}
	e.login("super@test.pe", "supersecreta")
	if code, body := e.post("/admin/frequencies", url.Values{"city": {"Barranca"}, "frequency": {"106.7"}, "band": {"FM"},
		"source": {"local"}, "active": {"on"}}); code != http.StatusSeeOther {
		t.Fatalf("crear Barranca = %d %s", code, body)
	}
	_, page := e.get("/admin/streams")
	for _, want := range []string{"<code>/radio</code>", "<code>/radio-barranca</code>", "/radio-barranca</code></td>", "4 oyentes", "Barranca - Tema",
		"un solo canal para todas las frecuencias"} {
		if !strings.Contains(page, want) {
			t.Errorf("Streams no muestra %q", want)
		}
	}
	if strings.Contains(page, "alert-error") {
		t.Fatal("sin PC conectadas no hay conflictos")
	}

	// La PC de Barranca (con su token) emite al montaje de Huacho y además manda la TV, igual que Huacho.
	ctx := context.Background()
	actor := domain.Actor{Email: "super@test.pe"}
	tokHuacho, err := e.app.Studio.GenerateToken(ctx, actor, 1)
	if err != nil {
		t.Fatal(err)
	}
	tokBarranca, err := e.app.Studio.GenerateToken(ctx, actor, 2)
	if err != nil {
		t.Fatal(err)
	}
	for tok, body := range map[string]string{
		tokHuacho:   `{"version":"1.6.0","status":{"radio":{"state":"en_vivo","target":"radio.pe:8010/radio"},"tv":{"state":"en_vivo"}}}`,
		tokBarranca: `{"version":"1.6.0","status":{"radio":{"state":"reconectando","target":"radio.pe:8010/radio"},"tv":{"state":"conectando"}}}`,
	} {
		if code, b, _ := e.studioReq(http.MethodPost, "/api/studio/emisor/heartbeat", tok, body); code != http.StatusOK {
			t.Fatalf("latido = %d %s", code, b)
		}
	}
	_, page = e.get("/admin/streams")
	if !strings.Contains(page, "envía la radio a /radio, el montaje de Huacho") || !strings.Contains(page, "Huacho y Barranca") {
		t.Fatal("Streams debe avisar el montaje ajeno y las dos TV")
	}
	if _, dash := e.get("/admin"); !strings.Contains(dash, "el montaje de Huacho") {
		t.Fatal("el inicio del panel también debe avisarlo")
	}
	if _, mon := e.get("/admin/studio"); !strings.Contains(mon, "el montaje de Huacho") {
		t.Fatal("Monitoreo del estudio también debe avisarlo")
	}
}
