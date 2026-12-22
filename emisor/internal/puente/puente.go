// Package puente es el servidor de Puente Jazler: corre en la PC donde está
// Jazler RadioStar 2 y publica en la red local el archivo de «lo que suena»
// (NowOnAir.xml), para que Club25 Emisor lo lea desde otra PC sin carpetas
// compartidas ni sesiones de Windows.
//
//	GET /nowonair.xml   el archivo tal cual (ETag; 304 si no cambió; 503 si no está)
//	GET /estado         JSON: archivo, fecha, lo que suena, direcciones para el emisor
//	GET /               página de estado para mirar desde el navegador
//
// Solo lee: no escribe nada en Jazler. Si no se le da un archivo fijo, lo busca
// (jazlerfind) y lo vuelve a buscar si desaparece (carpeta renombrada).
package puente

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"radioclub25/emisor/internal/jazlerfind"
	"radioclub25/emisor/internal/nowplaying"
)

// DefaultPort es el puerto del puente (y el que el emisor supone si no se escribe).
const DefaultPort = 8765

// Server publica el NowOnAir.xml de Jazler.
type Server struct {
	Fixed   string // archivo elegido a mano ("" = buscarlo)
	Port    int
	Version string
	Find    func() (string, error) // por defecto jazlerfind.Find
	Now     func() time.Time

	mu    sync.Mutex
	found string
}

// path devuelve el archivo a publicar (buscándolo si hace falta).
func (s *Server) path() (string, error) {
	if s.Fixed != "" {
		return s.Fixed, nil
	}
	s.mu.Lock()
	p := s.found
	s.mu.Unlock()
	if p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	find := s.Find
	if find == nil {
		find = jazlerfind.Find
	}
	p, err := find()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.found = p
	s.mu.Unlock()
	return p, nil
}

// Handler devuelve las rutas del puente.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /nowonair.xml", s.file)
	mux.HandleFunc("GET /estado", s.status)
	mux.HandleFunc("GET /{$}", s.page)
	return mux
}

func etag(st os.FileInfo) string {
	return `"` + strconv.FormatInt(st.ModTime().UnixNano(), 36) + "-" + strconv.FormatInt(st.Size(), 36) + `"`
}

func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, err := s.path()
	if err != nil {
		http.Error(w, "No se encontró NowOnAir.xml de Jazler en esta PC.", http.StatusServiceUnavailable)
		return
	}
	st, err := os.Stat(p)
	if err != nil {
		http.Error(w, "No se encuentra "+p, http.StatusServiceUnavailable)
		return
	}
	tag := etag(st)
	w.Header().Set("ETag", tag)
	w.Header().Set("X-Archivo", p)
	w.Header().Set("X-Modificado", st.ModTime().UTC().Format(time.RFC3339))
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "Jazler está escribiendo el archivo: reintente.", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/xml")
	_, _ = w.Write(data)
}

// Estado es lo que devuelve /estado.
type Estado struct {
	Version     string    `json:"version"`
	Archivo     string    `json:"archivo"`
	Existe      bool      `json:"existe"`
	Modificado  time.Time `json:"modificado"`
	HaceSeg     int       `json:"hace_s"`
	Sonando     string    `json:"sonando"`
	Tipo        string    `json:"tipo"`
	EsCancion   bool      `json:"es_cancion"`
	Modo        string    `json:"modo"`        // musica, tanda, satelite, espera
	ModoTexto   string    `json:"modo_texto"`  // para mostrar
	Direcciones []string  `json:"direcciones"` // lo que se escribe en el emisor
	Error       string    `json:"error,omitempty"`
}

func (s *Server) estado() Estado {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	e := Estado{Version: s.Version, Direcciones: Addresses(s.Port)}
	p, err := s.path()
	if err != nil {
		e.Error = "No se encontró NowOnAir.xml de Jazler en esta PC. ¿Jazler está instalado y exportando «lo que suena»?"
		return e
	}
	e.Archivo = p
	st, err := os.Stat(p)
	if err != nil {
		e.Error = "No se encuentra " + p
		return e
	}
	e.Existe, e.Modificado, e.HaceSeg = true, st.ModTime(), int(now().Sub(st.ModTime()).Seconds())
	if data, err := os.ReadFile(p); err == nil {
		if tr, ok := nowplaying.Parse(data); ok {
			e.Sonando, e.Tipo, e.EsCancion = tr.Title, tr.Kind, tr.IsSong
			e.Modo = nowplaying.Mode(tr)
			e.ModoTexto = nowplaying.ModeText(e.Modo)
		}
	}
	return e
}

func (s *Server) status(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(s.estado())
}

var pageTpl = template.Must(template.New("p").Parse(`<!DOCTYPE html>
<html lang="es"><head><meta charset="utf-8"><meta http-equiv="refresh" content="5">
<title>Puente Jazler</title>
<style>body{font-family:Segoe UI,Arial,sans-serif;max-width:720px;margin:2em auto;padding:0 1em;color:#1b1b2f}
h1{color:#1e2a78}code{background:#eef;padding:2px 6px;border-radius:4px;font-size:1.05em}
.ok{color:#0a7d32}.mal{color:#b00020}td{padding:4px 10px 4px 0;vertical-align:top}</style></head><body>
<h1>Puente Jazler {{.Version}}</h1>
<p>Publica en la red lo que suena en Jazler para que <b>Club25 Emisor</b> lo lea desde otra PC.</p>
{{if .Error}}<p class="mal"><b>{{.Error}}</b></p>{{end}}
<table>
<tr><td>Archivo</td><td>{{if .Archivo}}<code>{{.Archivo}}</code>{{else}}—{{end}}</td></tr>
<tr><td>Última actualización</td><td>{{if .Existe}}{{.Modificado.Format "02/01/2006 15:04:05"}} (hace {{.HaceSeg}} s){{else}}—{{end}}</td></tr>
<tr><td>Modo de Jazler</td><td>{{if .ModoTexto}}<b class="{{if eq .Modo "musica"}}ok{{else}}mal{{end}}">{{.ModoTexto}}</b> <span style="color:#666">(evento «{{.Tipo}}»)</span>{{else}}—{{end}}</td></tr>
<tr><td>Sonando</td><td>{{if .EsCancion}}<b class="ok">{{.Sonando}}</b>{{else if .Existe}}<span class="mal">sin canción</span>{{else}}—{{end}}</td></tr>
</table>
<h2>En Club25 Emisor</h2>
<p>Radio → Canciones → «Jazler en otra PC (Puente Jazler)», y en «Dirección del Puente Jazler» escriba:</p>
<ul>{{range .Direcciones}}<li><code>{{.}}</code></li>{{else}}<li>Sin red: conecte esta PC a la red local.</li>{{end}}</ul>
<p style="color:#666;font-size:.9em">Esta página se actualiza sola cada 5 segundos.</p>
</body></html>`))

func (s *Server) page(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = pageTpl.Execute(w, s.estado())
}

// Addresses son las direcciones http://IP:puerto de esta PC en la red local (IPv4).
func Addresses(port int) []string {
	var out []string
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, in := range ifs {
		if in.Flags&net.FlagUp == 0 || in.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := in.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil || ipn.IP.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, fmt.Sprintf("http://%s:%d", ipn.IP, port))
		}
	}
	return out
}
