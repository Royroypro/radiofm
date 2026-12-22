package puente

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"radioclub25/emisor/internal/nowplaying"
)

func TestSplitSources(t *testing.T) {
	got := SplitSources(" http://10.0.0.2:8765 \n192.168.1.30; C:\\Jazler\\Exports\\NowOnAir.xml,,http://10.0.0.2:8765\r\n")
	want := []string{"http://10.0.0.2:8765", "192.168.1.30", `C:\Jazler\Exports\NowOnAir.xml`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SplitSources = %q", got)
	}
	for s, want := range map[string]bool{`C:\a\NowOnAir.xml`: true, `\\PC-JAZLER\Exports\NowOnAir.xml`: true, "192.168.1.20": false, "http://pc:8765": false, "pc-jazler": false} {
		if IsPath(s) != want {
			t.Errorf("IsPath(%q) != %v", s, want)
		}
	}
}

func TestPriorityLastInWins(t *testing.T) {
	const hua, bar = "http://huacho:8765", "http://barranca:8765"
	song := func(src, title string) Result {
		return Result{Source: src, Track: nowplaying.Track{Title: title, IsSong: true, Kind: "song"}}
	}
	kind := func(src, k string) Result { return Result{Source: src, Track: nowplaying.Track{Kind: k}} }
	down := func(src string) Result { return Result{Source: src, Err: errors.New("no responde")} }

	var p Priority
	pin := ""
	now := time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)
	step := func(name string, d time.Duration, rs []Result, chosen int, song bool) {
		t.Helper()
		now = now.Add(d)
		if c, s := p.Choose(now, rs, pin); c != chosen || s != song {
			t.Fatalf("%s: Choose = %d,%v; quería %d,%v", name, c, s, chosen, song)
		}
	}
	// Al arrancar entran los dos a la vez: desempata el orden de la lista.
	step("arranque", 0, []Result{song(hua, "A"), song(bar, "B")}, 0, true)
	// Barranca se va al satélite; Huacho sigue.
	step("barranca en satélite", time.Minute, []Result{song(hua, "A"), kind(bar, "satellite")}, 0, true)
	step("barranca sigue fuera", time.Minute, []Result{song(hua, "A2"), kind(bar, "satellite")}, 0, true)
	// Barranca vuelve con programación propia: es la última que entra y manda.
	step("barranca entra", time.Minute, []Result{song(hua, "A3"), song(bar, "B2")}, 1, true)
	// Pausa corta en Barranca: suena Huacho mientras tanto, pero Barranca no pierde el turno.
	step("pausa corta", 5*time.Second, []Result{song(hua, "A4"), kind(bar, "idle")}, 0, true)
	step("vuelve tras la pausa", 5*time.Second, []Result{song(hua, "A4"), song(bar, "B3")}, 1, true)
	// Cuña propia de Barranca (la que manda): texto de cuñas, no la canción de Huacho.
	step("cuña de barranca", time.Minute, []Result{song(hua, "A5"), kind(bar, "spot")}, 1, false)
	// Barranca se desconecta: Huacho recupera la prioridad.
	step("barranca se cae", time.Minute, []Result{song(hua, "A6"), down(bar)}, 0, true)
	step("barranca sigue caída", time.Minute, []Result{song(hua, "A7"), down(bar)}, 0, true)
	// Huacho se apaga largo rato y vuelve: ahora Huacho es la última en entrar.
	step("huacho se apaga", time.Minute, []Result{down(hua), song(bar, "B4")}, 1, true)
	step("huacho sigue apagada", time.Minute, []Result{down(hua), song(bar, "B5")}, 1, true)
	step("huacho vuelve y manda", time.Minute, []Result{song(hua, "A8"), song(bar, "B6")}, 0, true)
	// Prioridad fijada a mano en Barranca: manda aunque Huacho entró después.
	pin = bar
	step("fijada barranca", time.Minute, []Result{song(hua, "A9"), song(bar, "B7")}, 1, true)
	step("fijada en cuña", time.Minute, []Result{song(hua, "A9"), kind(bar, "spot")}, 1, false)
	step("fijada en satélite: Huacho mientras tanto", time.Minute, []Result{song(hua, "A10"), kind(bar, "satellite")}, 0, true)
	step("fijada vuelve: manda al instante", 5*time.Second, []Result{song(hua, "A10"), song(bar, "B8")}, 1, true)
	pin = hua
	step("fijada huacho", time.Second, []Result{song(hua, "A10"), song(bar, "B8")}, 0, true)
	pin = ""
	// Nadie al aire.
	step("nadie", time.Minute, []Result{kind(hua, "idle"), down(bar)}, -1, false)
}

// Jazler con prioridad en satélite que informa un nombre fijo: se toma el otro
// hasta que su nombre de canción cambie.
func TestPriorityStaticName(t *testing.T) {
	const hua, bar = "http://huacho:8765", "http://barranca:8765"
	song := func(src, title string) Result {
		return Result{Source: src, Track: nowplaying.Track{Title: title, IsSong: true, Kind: "song"}}
	}
	p := Priority{StaticNames: []string{"Radio Club 25", "Radio Club 25 106.7 FM · Barranca"}}
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	step := func(name string, d time.Duration, rs []Result, chosen int) {
		t.Helper()
		now = now.Add(d)
		if c, _ := p.Choose(now, rs, bar); c != chosen {
			t.Fatalf("%s: manda %d; quería %d (fija: %q)", name, c, chosen, p.Static(rs[1].Source))
		}
	}
	step("barranca fijada con música", 0, []Result{song(hua, "A"), song(bar, "B")}, 1)
	// Satélite: Barranca informa el nombre de la radio → al instante, Huacho.
	step("satélite con el nombre de la radio", 3*time.Minute, []Result{song(hua, "A2"), song(bar, "RADIO CLUB 25")}, 0)
	if p.Static(bar) == "" {
		t.Fatal("debe explicar por qué Barranca tiene un nombre fijo")
	}
	step("sigue en satélite", 4*time.Minute, []Result{song(hua, "A3"), song(bar, "Radio Club 25")}, 0)
	// Vuelve la música en Barranca: cambia el nombre → manda al instante.
	step("vuelve la música", 2*time.Second, []Result{song(hua, "A3"), song(bar, "Grupo 5 - Motor y motivo")}, 1)
	// Un nombre que no es el de la radio pero no cambia en más de 8 min: fijo.
	step("nombre raro", 3*time.Minute, []Result{song(hua, "A4"), song(bar, "SATELITE CRP")}, 1)
	step("nombre raro sigue", 6*time.Minute, []Result{song(hua, "A5"), song(bar, "SATELITE CRP")}, 1)
	step("pasa de 8 minutos: fijo", 3*time.Minute, []Result{song(hua, "A6"), song(bar, "SATELITE CRP")}, 0)
	step("cambia: manda de nuevo", 5*time.Second, []Result{song(hua, "A6"), song(bar, "Agua Marina - Paloma ajena")}, 1)
	// Una canción que contiene el nombre pero es otra cosa no es nombre fijo.
	if p.isStaticName("Los Hermanos Yaipén - Radio Club 25 aniversario especial") {
		t.Fatal("una canción larga con el nombre dentro no es el nombre de la radio")
	}
}

// Barranca fijada y en satélite: Jazler informa un evento que no es canción (de
// tipo desconocido) desde que se abrió el emisor. Debe mandar Huacho hasta que
// Barranca vuelva a pasar canciones; una tanda corta de Barranca sí cuenta.
func TestPriorityPinnedSatelliteUnknownEvent(t *testing.T) {
	const hua, bar = "http://26.158.8.195:8765", "http://26.107.83.245:8765"
	song := func(src, title string) Result {
		return Result{Source: src, Track: nowplaying.Track{Title: title, IsSong: true, Kind: "song"}}
	}
	kind := func(src, k string) Result { return Result{Source: src, Track: nowplaying.Track{Kind: k}} }
	p := Priority{StaticNames: []string{"Radio Club 25"}}
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	step := func(name string, d time.Duration, rs []Result, chosen int, isSong bool) {
		t.Helper()
		now = now.Add(d)
		if c, s := p.Choose(now, rs, bar); c != chosen || s != isSong {
			t.Fatalf("%s: Choose = %d,%v; quería %d,%v (barranca: %q)", name, c, s, chosen, isSong, p.Static(bar))
		}
	}
	step("al abrir: barranca en satélite (evento program)", 0, []Result{song(hua, "MARTA SANCHEZ - DIME LA VERDAD"), kind(bar, "program")}, 0, true)
	if !strings.Contains(p.Static(bar), "satélite") {
		t.Fatalf("debe explicar el satélite: %q", p.Static(bar))
	}
	step("sigue el satélite", 30*time.Minute, []Result{song(hua, "OTRA"), kind(bar, "program")}, 0, true)
	step("vuelve la música en barranca", 5*time.Second, []Result{song(hua, "OTRA"), song(bar, "Grupo 5 - Motor y motivo")}, 1, true)
	step("tanda local de barranca", 3*time.Minute, []Result{song(hua, "OTRA 2"), kind(bar, "spot")}, 1, false)
	step("la tanda sigue (dentro de 10 min)", 5*time.Minute, []Result{song(hua, "OTRA 3"), kind(bar, "spot")}, 1, false)
	step("pasan 10 min sin canciones: satélite", 3*time.Minute, []Result{song(hua, "OTRA 4"), kind(bar, "program")}, 0, true)
}
