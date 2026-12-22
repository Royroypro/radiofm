package domain_test

import (
	"strings"
	"testing"
	"time"

	"radioclub25/internal/domain"
)

func TestTargetMount(t *testing.T) {
	for in, want := range map[string]string{
		"radioclub25peru.com:8010/radio":          "/radio",
		"radioclub25peru.com:8010/radio-barranca": "/radio-barranca",
		"10.0.0.1:8010radio":                      "/radio",
		"":                                        "",
		"radioclub25peru.com:8010":                "",
	} {
		if got := domain.TargetMount(in); got != want {
			t.Errorf("TargetMount(%q) = %q, quería %q", in, got, want)
		}
	}
}

func emisorState(now time.Time, radioTarget, radioState, tvState string) *domain.StudioState {
	seen := now.Add(-30 * time.Second)
	return &domain.StudioState{TokenHash: "x", EmisorLastSeen: &seen,
		EmisorStatusJSON: `{"radio":{"state":"` + radioState + `","target":"` + radioTarget + `"},"tv":{"state":"` + tvState + `"}}`}
}

func TestSignalConflicts(t *testing.T) {
	now := time.Now()
	huacho := domain.StationSignal{FrequencyID: 1, City: "Huacho", Mount: "/radio",
		State: emisorState(now, "radioclub25peru.com:8010/radio", "en_vivo", "en_vivo")}
	barranca := domain.StationSignal{FrequencyID: 2, City: "Barranca", Mount: "/radio-barranca",
		State: emisorState(now, "radioclub25peru.com:8010/radio-barranca", "en_vivo", "detenido")}

	if c := domain.SignalConflicts([]domain.StationSignal{huacho, barranca}, now, 3*time.Minute); len(c) != 0 {
		t.Fatalf("cada una en su montaje y una sola TV: sin conflictos, dio %v", c)
	}

	// Barranca emite al montaje de Huacho.
	barranca.State = emisorState(now, "radioclub25peru.com:8010/radio", "reconectando", "detenido")
	c := domain.SignalConflicts([]domain.StationSignal{huacho, barranca}, now, 3*time.Minute)
	if len(c[2]) != 1 || !strings.Contains(c[2][0].Text, "montaje de Huacho") || !strings.Contains(c[2][0].Text, "/radio-barranca") || len(c[1]) != 0 {
		t.Fatalf("montaje ajeno = %v", c)
	}
	// Detenido no pisa a nadie.
	barranca.State = emisorState(now, "radioclub25peru.com:8010/radio", "detenido", "detenido")
	if c := domain.SignalConflicts([]domain.StationSignal{huacho, barranca}, now, 3*time.Minute); len(c) != 0 {
		t.Fatalf("radio detenida no es conflicto: %v", c)
	}

	// Dos PC mandan la TV.
	barranca.State = emisorState(now, "radioclub25peru.com:8010/radio-barranca", "en_vivo", "conectando")
	c = domain.SignalConflicts([]domain.StationSignal{huacho, barranca}, now, 3*time.Minute)
	if len(c[1]) != 1 || len(c[2]) != 1 || !strings.Contains(c[1][0].Text, "Huacho y Barranca") {
		t.Fatalf("dos TV = %v", c)
	}

	// Una señal vieja (PC apagada) no cuenta.
	c = domain.SignalConflicts([]domain.StationSignal{huacho, barranca}, now.Add(10*time.Minute), 3*time.Minute)
	if len(c) != 0 {
		t.Fatalf("señales viejas: %v", c)
	}
}
