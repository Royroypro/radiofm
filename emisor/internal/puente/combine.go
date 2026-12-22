package puente

import (
	"strings"
	"time"

	"radioclub25/emisor/internal/nowplaying"
)

// Varias fuentes de Jazler (1.6.3): el emisor puede leer más de un Jazler, en orden
// de prioridad. Cada fuente es la dirección de un Puente Jazler (http://IP:8765,
// en la red local o por internet/VPN) o la ruta de un NowOnAir.xml (C:\…, \\PC\…).
// Sirve cuando dos estaciones comparten a ratos la programación: manda el último
// Jazler que entró al aire; si se va (satélite, espera, apagado), vuelve el anterior.

// SplitSources separa lo que escribe el operador (una por línea, o con comas o
// punto y coma) y quita vacías y repetidas.
func SplitSources(raw string) []string {
	f := func(r rune) bool { return r == '\n' || r == '\r' || r == ',' || r == ';' }
	seen := map[string]bool{}
	var out []string
	for _, s := range strings.FieldsFunc(raw, f) {
		s = strings.TrimSpace(s)
		if s == "" || seen[strings.ToLower(s)] {
			continue
		}
		seen[strings.ToLower(s)] = true
		out = append(out, s)
	}
	return out
}

// IsPath dice si la fuente es un archivo (C:\…, \\PC\carpeta\…, /…) y no un puente.
func IsPath(s string) bool {
	if strings.HasPrefix(s, `\\`) || strings.HasPrefix(s, "/") {
		return true
	}
	return len(s) >= 3 && s[1] == ':' && (s[2] == '\\' || s[2] == '/')
}

// Result es lo leído de una fuente en esta vuelta.
type Result struct {
	Source string
	Track  nowplaying.Track
	Err    error // no respondió / no se encontró: se pasa a la siguiente
}

// yields dice si, con este evento, la fuente deja paso a la siguiente: Jazler
// en espera, detenido, en satélite o enlace externo, o sin datos de la canción.
// Una cuña, un jingle o un sweeper propios NO dejan paso: al aire suena la
// publicidad local y el nombre de la canción de otra estación sería falso.
func yields(tr nowplaying.Track) bool {
	switch nowplaying.Mode(tr) {
	case nowplaying.ModeSatellite, nowplaying.ModeIdle:
		return true // satélite (rebroadcast) o en espera: deja paso al instante
	case nowplaying.ModeMusic:
		return false
	}
	k := strings.ToLower(tr.Kind)
	for _, w := range []string{"stream", "extern", "live"} {
		if strings.Contains(k, w) {
			return true
		}
	}
	return false
}

// active dice si la fuente está «al aire»: responde y Jazler pasa su propia
// programación (canción, cuña, jingle…), no espera ni satélite.
func active(r Result) bool {
	if r.Err != nil {
		return false
	}
	if r.Track.IsSong && strings.TrimSpace(r.Track.Title) != "" {
		return true
	}
	return !yields(r.Track)
}

// LeaveAfter es cuánto tiempo seguido tiene que estar una fuente sin informar
// (apagada, en espera, satélite) para perder su turno. Una pausa corta entre
// temas no le quita la prioridad.
var LeaveAfter = 30 * time.Second

// StaticAfter: un «nombre de canción» que no cambia en este tiempo (más de lo
// que dura un tema) es un nombre fijo, no música: Jazler en satélite suele
// informar siempre el nombre de la radio. Cuando el nombre cambia, la fuente
// vuelve a contar como al aire.
var StaticAfter = 8 * time.Minute

// BreakMax: una cuña, jingle u otro evento sin canción cuenta como «al aire»
// (tanda local entre temas) solo si esa fuente pasó una canción en este tiempo.
// Sin canciones desde antes (o nunca desde que abrió el emisor) es satélite o
// un programa externo: deja paso a la otra fuente hasta que vuelva la música.
var BreakMax = 10 * time.Minute

// Priority elige la fuente que manda con la regla «el último que entra tiene
// prioridad; si se va, el anterior la recupera». Recuerda cuándo entró cada
// fuente (dirección o ruta). El orden de la lista solo desempata (al arrancar).
type Priority struct {
	// StaticNames son nombres que nunca son una canción (el de la radio, el texto
	// de cuñas, el nombre del stream): una fuente que los informa no está al aire.
	StaticNames []string

	since    map[string]time.Time // cuándo entró al aire (cero = no está)
	inactive map[string]time.Time // desde cuándo no informa (cero = informa)
	title    map[string]string    // último nombre informado
	changed  map[string]time.Time // cuándo cambió ese nombre
	lastSong map[string]time.Time // última vez que informó una canción de verdad
	static   map[string]string    // por qué está fija ahora ("" = no lo está)
}

func (p *Priority) init() {
	if p.since == nil {
		p.since, p.inactive = map[string]time.Time{}, map[string]time.Time{}
		p.title, p.changed, p.static = map[string]string{}, map[string]time.Time{}, map[string]string{}
		p.lastSong = map[string]time.Time{}
	}
}

// norm deja solo letras y números en minúscula («Radio Club 25!» → «radioclub25»).
func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r > 127 {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isStaticName dice si el título es el nombre de la radio y no una canción.
func (p *Priority) isStaticName(title string) bool {
	t := norm(title)
	if t == "" {
		return false
	}
	for _, n := range p.StaticNames {
		n = norm(n)
		if n == "" {
			continue
		}
		if t == n || (len(t) >= 6 && strings.Contains(n, t)) || (strings.Contains(t, n) && len(t)-len(n) <= 4) {
			return true
		}
	}
	return false
}

// observe actualiza lo que se sabe de la fuente y dice si está al aire.
func (p *Priority) observe(now time.Time, r Result) bool {
	k := strings.ToLower(r.Source)
	p.static[k] = ""
	if !active(r) {
		if r.Err == nil {
			p.static[k] = "Jazler " + nowplaying.ModeText(nowplaying.Mode(r.Track)) + " (evento «" + r.Track.Kind + "»)"
		}
		return false
	}
	if !r.Track.IsSong {
		// Cuña, jingle… propios: al aire solo dentro de una tanda entre canciones.
		last := p.lastSong[k]
		if !last.IsZero() && now.Sub(last) < BreakMax {
			return true
		}
		if last.IsZero() {
			p.static[k] = "sin canciones (evento «" + r.Track.Kind + "»): satélite o programa externo"
		} else {
			p.static[k] = "sin canciones hace " + now.Sub(last).Truncate(time.Minute).String() + " (evento «" + r.Track.Kind + "»): satélite o programa externo"
		}
		return false
	}
	t := strings.TrimSpace(r.Track.Title)
	if t != p.title[k] {
		p.title[k], p.changed[k] = t, now
	}
	switch {
	case p.isStaticName(t):
		p.static[k] = "informa el nombre de la radio (" + t + "), no una canción"
		return false
	case now.Sub(p.changed[k]) >= StaticAfter:
		p.static[k] = "el nombre «" + t + "» no cambia hace " + now.Sub(p.changed[k]).Truncate(time.Minute).String()
		return false
	}
	p.lastSong[k] = now
	return true
}

// Choose devuelve la fuente que manda (-1 si ninguna está al aire). Si la que
// manda está en una cuña o jingle propios, song es false: se manda el texto de
// cuñas y no la canción de otra estación.
//
// pinned es la fuente con prioridad fijada a mano ("" = automática): manda
// siempre que esté al aire; si no lo está (apagada, satélite, espera o con un
// nombre fijo), se elige entre las demás con la regla automática hasta que
// vuelva (por ejemplo, cuando su nombre de canción cambia).
func (p *Priority) Choose(now time.Time, rs []Result, pinned string) (chosen int, song bool) {
	p.init()
	seen := map[string]bool{}
	on := make([]bool, len(rs))
	for i, r := range rs {
		k := strings.ToLower(r.Source)
		seen[k] = true
		on[i] = p.observe(now, r)
		if on[i] {
			delete(p.inactive, k)
			if p.since[k].IsZero() {
				p.since[k] = now // entra al aire
			}
			continue
		}
		if p.inactive[k].IsZero() {
			p.inactive[k] = now
		}
		if now.Sub(p.inactive[k]) >= LeaveAfter {
			delete(p.since, k) // salió: al volver entrará como la más reciente
		}
	}
	for k := range p.title { // fuentes quitadas de la lista
		if !seen[k] {
			delete(p.since, k)
			delete(p.inactive, k)
			delete(p.title, k)
			delete(p.changed, k)
			delete(p.static, k)
			delete(p.lastSong, k)
		}
	}
	chosen = -1
	for i, r := range rs {
		if pinned != "" && strings.EqualFold(r.Source, pinned) && on[i] {
			chosen = i // la fijada a mano está al aire: manda ella
		}
	}
	if chosen < 0 {
		var best time.Time
		for i, r := range rs {
			if !on[i] {
				continue
			}
			t := p.since[strings.ToLower(r.Source)]
			if chosen < 0 || t.After(best) {
				chosen, best = i, t
			}
		}
	}
	if chosen < 0 {
		return -1, false
	}
	tr := rs[chosen].Track
	return chosen, tr.IsSong && strings.TrimSpace(tr.Title) != ""
}

// Since dice cuándo entró al aire la fuente (cero si no está), para mostrarlo
// al probar la conexión.
func (p *Priority) Since(src string) time.Time { return p.since[strings.ToLower(src)] }

// Static dice por qué la fuente tiene ahora un nombre fijo ("" si no lo tiene).
func (p *Priority) Static(src string) string { return p.static[strings.ToLower(src)] }

// Clone copia el estado (para probar sin cambiar el de la emisión).
func (p *Priority) Clone() *Priority {
	c := &Priority{StaticNames: append([]string(nil), p.StaticNames...)}
	c.init()
	for k, v := range p.since {
		c.since[k] = v
	}
	for k, v := range p.inactive {
		c.inactive[k] = v
	}
	for k, v := range p.title {
		c.title[k] = v
	}
	for k, v := range p.changed {
		c.changed[k] = v
	}
	for k, v := range p.lastSong {
		c.lastSong[k] = v
	}
	return c
}
