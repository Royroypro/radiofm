package ui

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"radioclub25/emisor/internal/config"
	"radioclub25/emisor/internal/puente"
)

func jazlerXML(kind, artist, title string) string {
	return `<?xml version="1.0"?><Schedule System="Jazler"><Event status="happening" eventType="` + kind +
		`"><Song title="` + title + `"><Artist name="` + artist + `"></Artist></Song></Event></Schedule>`
}

// Dos Jazler (Huacho y Barranca): si el que manda está en satélite se toma el otro;
// si está en una cuña propia, el texto de cuñas; el último que entra al aire manda.
func TestTitleRemoteSeveralJazler(t *testing.T) {
	dir := t.TempDir()
	propio, otro := filepath.Join(dir, "propio.xml"), filepath.Join(dir, "otro.xml")
	write := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(propio, jazlerXML("song", "Grupo 5", "Motor y motivo"))
	write(otro, jazlerXML("song", "Agua Marina", "Paloma ajena"))
	s1 := httptest.NewServer((&puente.Server{Fixed: propio}).Handler())
	defer s1.Close()
	s2 := httptest.NewServer((&puente.Server{Fixed: otro}).Handler())
	defer s2.Close()

	a := &App{}
	tc := config.Titles{Source: config.TitlesJazlerRemote, IdleText: "Radio Club 25", Remote: s1.URL + "\n" + s2.URL}
	want := func(step, title string) {
		t.Helper()
		a.pollTitleRemote(tc)
		if got := a.NowPlaying().Title; got != title {
			t.Fatalf("%s: título = %q; quería %q", step, got, title)
		}
	}
	want("el propio manda", "Grupo 5 - Motor y motivo")
	write(propio, jazlerXML("satellite", "", ""))
	want("propio en satélite: el otro", "Agua Marina - Paloma ajena")
	write(propio, jazlerXML("idle", "", ""))
	want("propio en espera: el otro", "Agua Marina - Paloma ajena")
	write(propio, jazlerXML("spot", "", "Cuña Ferretería"))
	want("propio en cuña: texto de cuñas", "Radio Club 25")
	s1.Close()
	want("propio apagado: el otro", "Agua Marina - Paloma ajena")
	if st := a.NowPlaying().Status; !strings.Contains(st, "No se pudo conectar") {
		t.Fatalf("debe avisar que el propio no responde: %q", st)
	}

	// El último que entra manda: el otro sale (más de LeaveAfter) y vuelve.
	old := puente.LeaveAfter
	puente.LeaveAfter = 0
	defer func() { puente.LeaveAfter = old }()
	tc.Remote = filepath.Join(dir, "propio.xml") + "\n" + otro
	write(propio, jazlerXML("song", "Grupo 5", "Motor y motivo"))
	a.resetTitleFile()
	want("propio manda (orden de la lista)", "Grupo 5 - Motor y motivo")
	write(otro, jazlerXML("satellite", "", ""))
	want("otro en satélite", "Grupo 5 - Motor y motivo")
	write(otro, jazlerXML("song", "Agua Marina", "Paloma ajena"))
	want("otro vuelve: es el último en entrar y manda", "Agua Marina - Paloma ajena")
	write(otro, jazlerXML("idle", "", ""))
	want("otro se va: el propio recupera la prioridad", "Grupo 5 - Motor y motivo")

	// Una ruta de archivo también vale como fuente.
	write(otro, jazlerXML("song", "Agua Marina", "Paloma ajena"))
	tc.Remote = otro
	a.resetTitleFile()
	want("archivo", "Agua Marina - Paloma ajena")
}

// El Jazler con prioridad fijada pasa al satélite e informa «Radio Club 25» como
// canción: se toma el otro hasta que vuelva a cambiar el nombre.
func TestTitleRemotePinnedStatic(t *testing.T) {
	dir := t.TempDir()
	hua, bar := filepath.Join(dir, "huacho.xml"), filepath.Join(dir, "barranca.xml")
	write := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(hua, jazlerXML("song", "Grupo 5", "Motor y motivo"))
	write(bar, jazlerXML("song", "Agua Marina", "Paloma ajena"))
	a := &App{}
	tc := config.Titles{Source: config.TitlesJazlerRemote, IdleText: "Radio Club 25", Remote: hua + "\n" + bar, Pinned: bar}
	want := func(step, title string) {
		t.Helper()
		a.pollTitleRemote(tc)
		if got := a.NowPlaying().Title; got != title {
			t.Fatalf("%s: título = %q; quería %q", step, got, title)
		}
	}
	want("fijada barranca", "Agua Marina - Paloma ajena")
	write(bar, jazlerXML("song", "", "Radio Club 25"))
	want("barranca en satélite con nombre fijo: huacho", "Grupo 5 - Motor y motivo")
	write(bar, jazlerXML("song", "Corazón Serrano", "Mía"))
	want("barranca vuelve con música", "Corazón Serrano - Mía")
}

// Caso real de Barranca: prioridad fijada en su Jazler, que está en satélite y
// escribe un evento que no es canción; Huacho pasa música.
func TestTitleRemotePinnedSatelliteEvent(t *testing.T) {
	dir := t.TempDir()
	hua, bar := filepath.Join(dir, "huacho.xml"), filepath.Join(dir, "barranca.xml")
	write := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(hua, jazlerXML("song", "MARTA SANCHEZ", "DIME LA VERDAD (1995)"))
	write(bar, jazlerXML("program", "", "Enlace satelital"))
	a := &App{}
	tc := config.Titles{Source: config.TitlesJazlerRemote, IdleText: "Radio Club 25", Remote: hua + "\n" + bar, Pinned: bar}
	a.pollTitleRemote(tc)
	if got := a.NowPlaying().Title; got != "MARTA SANCHEZ - DIME LA VERDAD (1995)" {
		t.Fatalf("barranca en satélite: título = %q; quería la canción de Huacho", got)
	}
	write(bar, jazlerXML("song", "Corazón Serrano", "Mía"))
	a.pollTitleRemote(tc)
	if got := a.NowPlaying().Title; got != "Corazón Serrano - Mía" {
		t.Fatalf("vuelve la música en barranca: título = %q", got)
	}
}

// Con el XML real de Barranca en satélite (eventType="rebroadcast") y la
// prioridad fijada en Barranca, manda Huacho al instante, aunque Barranca haya
// pasado música hace un momento (no es una tanda).
func TestTitleRemoteRebroadcast(t *testing.T) {
	dir := t.TempDir()
	hua, bar := filepath.Join(dir, "huacho.xml"), filepath.Join(dir, "barranca.xml")
	write := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(hua, jazlerXML("song", "MARTA SANCHEZ", "DIME LA VERDAD (1995)"))
	write(bar, jazlerXML("song", "Corazón Serrano", "Mía"))
	a := &App{}
	tc := config.Titles{Source: config.TitlesJazlerRemote, IdleText: "Radio Club 25", Remote: hua + "\n" + bar, Pinned: bar}
	poll := func() string { a.pollTitleRemote(tc); return a.NowPlaying().Title }
	if got := poll(); got != "Corazón Serrano - Mía" {
		t.Fatalf("barranca con música: %q", got)
	}
	write(bar, `<Schedule System="Jazler">
<Event status="happening" startTime="03:31:53" eventType="rebroadcast">
<Announcement Display="Sorry, this service is not available at the moment."/>
<Song title=""><Artist name=""> </Artist></Song>
</Event>
</Schedule>`)
	if got := poll(); got != "MARTA SANCHEZ - DIME LA VERDAD (1995)" {
		t.Fatalf("barranca en rebroadcast: título = %q; quería la canción de Huacho", got)
	}
	msg, err := a.TestPuente(tc.Remote)
	if err != nil || !strings.Contains(msg, "satélite") {
		t.Fatalf("Probar conexión debe decir satélite: %q %v", msg, err)
	}
}
