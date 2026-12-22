// Puente Jazler: corre en la PC de Jazler RadioStar 2 (sin ventana) y publica en
// la red local lo que suena (NowOnAir.xml) para Club25 Emisor en otra PC.
// Ver internal/puente. Lo instala el instalador de Club25 Emisor (componente
// «Puente Jazler») y arranca con Windows.
//
//	puente-jazler.exe [-puerto 8765] [-archivo C:\…\Exports\NowOnAir.xml] [-abrir]
//
// -abrir abre la página de estado en el navegador (si el puente ya está corriendo,
// solo abre la página). Registro: %LOCALAPPDATA%\Club25 Puente Jazler\puente.log
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"radioclub25/emisor/internal/puente"
)

// Version se fija al compilar: -ldflags "-X main.Version=1.0.0".
var Version = "1.0.0"

func main() {
	port := flag.Int("puerto", puente.DefaultPort, "puerto HTTP en la red local")
	file := flag.String("archivo", "", "NowOnAir.xml de Jazler (vacío = buscarlo solo)")
	open := flag.Bool("abrir", false, "abrir la página de estado en el navegador")
	flag.Parse()

	logw := openLog()
	log.SetOutput(logw)
	log.SetFlags(log.LstdFlags)
	url := fmt.Sprintf("http://localhost:%d/", *port)

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		// Casi siempre: ya hay un puente corriendo (arranque con Windows + acceso directo).
		log.Printf("No se pudo abrir el puerto %d (¿el puente ya está corriendo?): %v", *port, err)
		if *open {
			openBrowser(url)
		}
		return
	}
	s := &puente.Server{Fixed: *file, Port: *port, Version: Version}
	log.Printf("Puente Jazler %s escuchando en el puerto %d. Direcciones para el emisor: %v", Version, *port, puente.Addresses(*port))
	if *open {
		go func() { time.Sleep(500 * time.Millisecond); openBrowser(url) }()
	}
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("El servidor se detuvo: %v", err)
	}
}

func openLog() io.Writer {
	base, err := os.UserCacheDir() // en Windows: %LOCALAPPDATA%
	if err != nil {
		return os.Stderr
	}
	dir := filepath.Join(base, "Club25 Puente Jazler")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return os.Stderr
	}
	p := filepath.Join(dir, "puente.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 2<<20 {
		_ = os.Rename(p, p+".1")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return os.Stderr
	}
	return f
}

func openBrowser(url string) {
	if runtime.GOOS == "windows" {
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
}
