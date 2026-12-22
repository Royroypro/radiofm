package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"radioclub25/emisor/internal/config"
	"radioclub25/emisor/internal/jazlerfind"
	"radioclub25/emisor/internal/nowplaying"
	"radioclub25/emisor/internal/panel"
	"radioclub25/emisor/internal/puente"
	runnerpkg "radioclub25/emisor/internal/runner"
)

// TitlePoll es cada cuánto se mira el archivo de Jazler (o de otro programa).
var TitlePoll = 1500 * time.Millisecond

// NowPlaying es lo que muestra la ventana en «Sonando ahora».
type NowPlaying struct {
	Title  string `json:"title"`  // último título enviado (o por enviar)
	Source string `json:"source"` // manual, jazler, file
	Kind   string `json:"kind"`   // song, spot, idle, texto…
	Status string `json:"status"` // explicación: archivo no encontrado, Opus no admite títulos…
	Sent   bool   `json:"sent"`   // ya llegó a Icecast
	From   string `json:"from"`   // de qué Jazler salió (varios Jazler)
}

// titles guarda el estado del envío de títulos.
type titles struct {
	mu         sync.Mutex
	np         NowPlaying
	want       string    // título que debería estar en Icecast
	sentTitle  string    // último título que aceptó Icecast
	sentLive   time.Time // conexión de la radio en la que se envió (si cambia, se reenvía)
	fileMod    time.Time
	fileSize   int64
	remote     map[string]*remoteSrc // Jazler en otra PC: lo último de cada fuente
	remotePick string                // fuente y título elegidos la última vez
	prio       puente.Priority       // «el último que entra manda»
	lastErr    string
}

// titleLoop vigila el archivo de lo que suena y mantiene el título en Icecast.
func (a *App) titleLoop(ctx context.Context) {
	t := time.NewTicker(TitlePoll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.pollTitleFile()
			a.syncTitle()
		}
	}
}

// pollTitleFile lee el archivo de Jazler (u otro programa, o Jazler en otra PC
// por Puente Jazler) si cambió.
func (a *App) pollTitleFile() {
	a.mu.Lock()
	tc := a.cfg.Radio.Titles
	a.mu.Unlock()
	switch tc.Source {
	case config.TitlesJazlerRemote:
		a.pollTitleRemote(tc)
		return
	case config.TitlesJazler, config.TitlesFile:
	default:
		return
	}
	path := tc.File
	if path == "" && tc.Source == config.TitlesJazler {
		path = config.JazlerNowOnAir
	}
	st, err := os.Stat(path)
	if err != nil {
		if tc.Source == config.TitlesJazler {
			// La carpeta de Jazler pudo cambiar de nombre: se busca y se usa la nueva.
			if p, ferr := jazlerfind.Find(); ferr == nil && p != path {
				a.log("Título: no se encuentra %s; se usa %s (carpeta de Jazler encontrada).", path, p)
				a.mu.Lock()
				a.cfg.Radio.Titles.File = p
				c := a.cfg
				a.mu.Unlock()
				_ = a.saveConfigQuiet(c)
				return
			}
		}
		a.setTitleStatus(tc.Source, "No se encuentra "+path+(map[bool]string{true: " (¿Jazler está instalado en otra carpeta?)"}[tc.Source == config.TitlesJazler]))
		return
	}
	a.tt.mu.Lock()
	same := st.ModTime().Equal(a.tt.fileMod) && st.Size() == a.tt.fileSize
	a.tt.mu.Unlock()
	if same {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return // Jazler lo está escribiendo: próxima vuelta
	}
	if a.applyTitleData(tc, data) {
		a.tt.mu.Lock()
		a.tt.fileMod, a.tt.fileSize = st.ModTime(), st.Size()
		a.tt.mu.Unlock()
	}
}

// remoteSrc recuerda lo último leído de una fuente (puente o archivo) para no
// volver a bajar ni a interpretar lo que no cambió.
type remoteSrc struct {
	etag    string
	mod     time.Time
	size    int64
	tr      nowplaying.Track
	have    bool
	lastErr string
}

// pollTitleRemote lee uno o varios Jazler (Puente Jazler o archivos), en orden de
// y manda el del último Jazler que entró al aire (puente.Priority): si ese se va
// (satélite, espera, apagado), el anterior recupera la prioridad.
func (a *App) pollTitleRemote(tc config.Titles) {
	srcs := puente.SplitSources(tc.Remote)
	if len(srcs) == 0 {
		a.setTitleStatus(tc.Source, "Escriba la dirección del Puente Jazler (la muestra el puente en la PC de Jazler, por ejemplo http://192.168.1.20:8765).")
		return
	}
	a.tt.mu.Lock()
	if a.tt.remote == nil {
		a.tt.remote = map[string]*remoteSrc{}
	}
	prev := make([]remoteSrc, len(srcs))
	for i, s := range srcs {
		if r := a.tt.remote[s]; r != nil {
			prev[i] = *r
		}
	}
	a.tt.mu.Unlock()

	results := make([]puente.Result, len(srcs))
	next := make([]remoteSrc, len(srcs))
	var wg sync.WaitGroup
	for i, s := range srcs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			next[i] = readSource(s, prev[i])
			results[i] = puente.Result{Source: s, Track: next[i].tr}
			if next[i].lastErr != "" || !next[i].have {
				results[i].Err = errors.New(orDash(next[i].lastErr))
			}
		}()
	}
	wg.Wait()

	a.tt.mu.Lock()
	keep := map[string]*remoteSrc{}
	for i, s := range srcs {
		r := next[i]
		keep[s] = &r
	}
	a.tt.remote = keep
	a.tt.mu.Unlock()

	// Avisos: fuentes que no responden (la emisión y las demás fuentes siguen).
	var bad []string
	for i, r := range next {
		if r.lastErr != "" {
			label := srcs[i]
			if len(srcs) > 1 {
				label = fmt.Sprintf("Fuente %d (%s)", i+1, srcs[i])
			}
			bad = append(bad, label+": "+r.lastErr)
			if r.lastErr != prev[i].lastErr {
				a.log("Título: %s: %s", srcs[i], r.lastErr)
			}
		} else if prev[i].lastErr != "" {
			a.log("Título: %s responde de nuevo.", srcs[i])
		}
	}

	names := a.staticNames(tc)
	a.tt.mu.Lock()
	a.tt.prio.StaticNames = names
	chosen, song := a.tt.prio.Choose(time.Now(), results, tc.Pinned)
	a.tt.mu.Unlock()
	stopped := -1
	if chosen >= 0 && !song {
		chosen, stopped = -1, chosen // cuña/jingle propios del que manda
	}
	var tr nowplaying.Track
	from := "Jazler en otra PC"
	pick := "-"
	switch {
	case chosen >= 0:
		tr = results[chosen].Track
		if len(srcs) > 1 {
			from = fmt.Sprintf("fuente %d: %s", chosen+1, srcs[chosen])
		}
		pick = fmt.Sprintf("%d|%s", chosen, tr.Title)
	case stopped >= 0:
		tr = results[stopped].Track
		pick = fmt.Sprintf("stop%d|%s", stopped, tr.Kind)
	default:
		tr = nowplaying.Track{Kind: "idle"}
		for _, r := range results {
			if r.Err == nil {
				tr = r.Track
				break
			}
		}
		pick = "none|" + tr.Kind
	}
	if len(bad) == len(srcs) {
		a.setTitleStatus(tc.Source, strings.Join(bad, " · "))
		return // ninguna responde: se deja el último título
	}
	a.tt.mu.Lock()
	same := pick == a.tt.remotePick
	a.tt.remotePick = pick
	a.tt.mu.Unlock()
	if !same {
		a.applyTrack(tc, tr, from)
	}
	if len(bad) > 0 {
		a.setTitleStatus(tc.Source, strings.Join(bad, " · "))
	} else {
		a.clearTitleStatus()
	}
}

// readSource lee una fuente: Puente Jazler (con ETag) o archivo (si cambió).
func readSource(src string, prev remoteSrc) remoteSrc {
	out := prev
	out.lastErr = ""
	if puente.IsPath(src) {
		st, err := os.Stat(src)
		if err != nil {
			out.lastErr, out.have = "no se encuentra el archivo", false
			return out
		}
		if prev.have && st.ModTime().Equal(prev.mod) && st.Size() == prev.size {
			return out
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return out // Jazler lo está escribiendo: se mantiene lo anterior
		}
		if tr, ok := nowplaying.Parse(data); ok {
			out.tr, out.have, out.mod, out.size = tr, true, st.ModTime(), st.Size()
		}
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	etag := ""
	if prev.have {
		etag = prev.etag
	}
	data, tag, notModified, err := puente.Fetch(ctx, src, etag)
	switch {
	case err != nil:
		out.lastErr, out.have = err.Error(), false
	case notModified:
	default:
		if tr, ok := nowplaying.Parse(data); ok {
			out.tr, out.have, out.etag = tr, true, tag
		}
	}
	return out
}

// applyTitleData interpreta el contenido de «lo que suena» y deja listo el
// título a enviar. false si el archivo estaba a medio escribir.
func (a *App) applyTitleData(tc config.Titles, data []byte) bool {
	tr, ok := nowplaying.Parse(data)
	if !ok {
		return false
	}
	from := map[string]string{config.TitlesJazler: "Jazler", config.TitlesJazlerRemote: "Jazler en otra PC"}[tc.Source]
	if from == "" {
		from = "archivo"
	}
	a.applyTrack(tc, tr, from)
	return true
}

// applyTrack deja listo el título a enviar según lo que suena (from: de dónde salió, para el registro).
func (a *App) applyTrack(tc config.Titles, tr nowplaying.Track, from string) {
	a.tt.mu.Lock()
	want := tr.Title
	if !tr.IsSong {
		want = strings.TrimSpace(tc.IdleText) // cuñas/jingles/pausa/satélite: texto de la radio ("" = dejar el anterior)
		if want == "" {
			want = a.tt.want
		}
	}
	changed := want != a.tt.want
	a.tt.want = want
	a.tt.np = NowPlaying{Title: want, Source: tc.Source, Kind: tr.Kind, Sent: want == a.tt.sentTitle, From: from}
	a.tt.mu.Unlock()
	if changed {
		a.log("Sonando (%s): %s", from, orDash(want))
	}
	a.emitNowPlaying()
}

// clearTitleStatus borra el aviso (el puente volvió a responder).
func (a *App) clearTitleStatus() {
	a.tt.mu.Lock()
	had := a.tt.np.Status != "" && a.tt.lastErr == ""
	if had {
		a.tt.np.Status = ""
	}
	a.tt.mu.Unlock()
	if had {
		a.emitNowPlaying()
	}
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// syncTitle manda a Icecast el título pendiente cuando la radio está al aire,
// y lo reenvía si la radio se reconectó (Icecast lo olvida con cada conexión).
func (a *App) syncTitle() {
	st := a.radio.Status()
	if st.State != runnerpkg.Live {
		return
	}
	a.tt.mu.Lock()
	want, sent, sentLive := a.tt.want, a.tt.sentTitle, a.tt.sentLive
	a.tt.mu.Unlock()
	if want == "" || (want == sent && sentLive.Equal(st.LiveSince)) {
		return
	}
	// Esperar 2 s tras conectar: Icecast tarda un instante en tener el montaje listo.
	if time.Since(st.LiveSince) < 2*time.Second {
		return
	}
	if err := a.pushTitle(want); err != nil {
		a.tt.mu.Lock()
		repeat := a.tt.lastErr == err.Error()
		a.tt.lastErr = err.Error()
		a.tt.np.Status = err.Error()
		a.tt.np.Sent = false
		a.tt.mu.Unlock()
		if !repeat {
			a.log("Título: %v", err)
		}
		a.emitNowPlaying()
		return
	}
	a.tt.mu.Lock()
	a.tt.sentTitle, a.tt.sentLive, a.tt.lastErr = want, st.LiveSince, ""
	a.tt.np.Title, a.tt.np.Sent, a.tt.np.Status = want, true, ""
	a.tt.mu.Unlock()
	a.log("Título enviado a Icecast: %s", want)
	a.emitNowPlaying()
}

func (a *App) pushTitle(title string) error {
	a.mu.Lock()
	r := a.cfg.Radio
	a.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return panel.UpdateSong(ctx, r, title)
}

func (a *App) setTitleStatus(source, status string) {
	a.tt.mu.Lock()
	changed := a.tt.np.Status != status
	a.tt.np.Source, a.tt.np.Status = source, status
	a.tt.mu.Unlock()
	if changed {
		a.log("Título: %s", status)
		a.emitNowPlaying()
	}
}

func (a *App) emitNowPlaying() {
	if a.ctx != nil {
		a.Emit(a.ctx, "sonando", a.NowPlaying())
	}
}

// NowPlaying devuelve lo que suena según el emisor.
func (a *App) NowPlaying() NowPlaying {
	a.tt.mu.Lock()
	defer a.tt.mu.Unlock()
	return a.tt.np
}

// SendSong pone un título a mano (o desde la lista de canciones). Si la radio
// no está al aire, queda pendiente y se envía al conectar.
func (a *App) SendSong(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("Escriba el título.")
	}
	a.tt.mu.Lock()
	a.tt.want = title
	a.tt.np = NowPlaying{Title: title, Source: config.TitlesManual, Kind: "song"}
	a.tt.mu.Unlock()
	if a.radio.Status().State != runnerpkg.Live {
		a.log("Título pendiente (se enviará al estar la radio al aire): %s", title)
		a.emitNowPlaying()
		return nil
	}
	if err := a.pushTitle(title); err != nil {
		return err
	}
	a.tt.mu.Lock()
	a.tt.sentTitle, a.tt.sentLive = title, a.radio.Status().LiveSince
	a.tt.np.Sent = true
	a.tt.mu.Unlock()
	a.log("Título enviado a Icecast: %s", title)
	a.emitNowPlaying()
	return nil
}

// Playlist es una lista de canciones cargada.
type Playlist struct {
	Path   string   `json:"path"`
	Titles []string `json:"titles"`
}

// LoadPlaylist abre el diálogo de Windows para elegir una lista de canciones.
func (a *App) LoadPlaylist() (Playlist, error) {
	if a.ctx == nil {
		return Playlist{}, errors.New("sin ventana")
	}
	a.mu.Lock()
	dir := filepath.Dir(a.cfg.Radio.Titles.Playlist)
	a.mu.Unlock()
	path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title: "Lista de canciones", DefaultDirectory: dir,
		Filters: []wruntime.FileFilter{
			{DisplayName: "Listas (*.m3u, *.m3u8, *.pls, *.txt, *.csv)", Pattern: "*.m3u;*.m3u8;*.pls;*.txt;*.csv"},
			{DisplayName: "Todos los archivos", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return Playlist{}, err
	}
	return a.ReadPlaylist(path)
}

// ReadPlaylist lee una lista de canciones (y la recuerda para la próxima vez).
func (a *App) ReadPlaylist(path string) (Playlist, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Playlist{}, errors.New("No se pudo abrir la lista: " + err.Error())
	}
	titles := nowplaying.ParsePlaylist(path, data)
	if len(titles) == 0 {
		return Playlist{}, errors.New("La lista no tiene canciones reconocibles.")
	}
	a.mu.Lock()
	c := a.cfg
	a.mu.Unlock()
	if c.Radio.Titles.Playlist != path {
		c.Radio.Titles.Playlist = path
		if err := a.SaveConfig(c); err != nil {
			return Playlist{}, err
		}
	}
	a.log("Lista de canciones: %s (%d)", filepath.Base(path), len(titles))
	return Playlist{Path: path, Titles: titles}, nil
}

// LastPlaylist vuelve a leer la última lista usada (al abrir el programa).
func (a *App) LastPlaylist() Playlist {
	a.mu.Lock()
	p := a.cfg.Radio.Titles.Playlist
	a.mu.Unlock()
	if p == "" {
		return Playlist{}
	}
	pl, err := a.ReadPlaylist(p)
	if err != nil {
		return Playlist{}
	}
	return pl
}

// DetectJazler busca dónde publica Jazler lo que suena.
func (a *App) DetectJazler() (string, error) {
	if p, err := jazlerfind.Find(); err == nil {
		return p, nil // también encuentra la carpeta de Jazler si se le cambió el nombre
	}
	return "", errors.New("No se encontró Jazler RadioStar 2 en esta PC. Escriba la ruta de NowOnAir.xml (carpeta Exports de Jazler) o, si Jazler está en otra PC, elija «Jazler en otra PC (Puente Jazler)».")
}

// TestPuente prueba cada fuente de «Jazler en otra PC» (puentes o archivos, en
// orden de prioridad) y dice qué suena en cada una y cuál mandaría ahora.
func (a *App) TestPuente(addr string) (string, error) {
	srcs := puente.SplitSources(addr)
	if len(srcs) == 0 {
		_, err := puente.NormalizeURL("")
		return "", err
	}
	results := make([]puente.Result, len(srcs))
	var wg sync.WaitGroup
	for i, s := range srcs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := readSource(s, remoteSrc{})
			results[i] = puente.Result{Source: s, Track: r.tr}
			if r.lastErr != "" || !r.have {
				results[i].Err = errors.New(map[bool]string{true: r.lastErr, false: "el archivo de Jazler está incompleto: pruebe de nuevo"}[r.lastErr != ""])
			}
		}()
	}
	wg.Wait()
	var lines []string
	ok := 0
	for i, r := range results {
		var what string
		switch {
		case r.Err != nil:
			what = "✗ " + r.Err.Error()
		case r.Track.IsSong:
			what, ok = "✓ sonando: "+r.Track.Title, ok+1
		default:
			what, ok = "✓ responde; Jazler "+nowplaying.ModeText(nowplaying.Mode(r.Track))+" (evento «"+r.Track.Kind+"»)", ok+1
		}
		lines = append(lines, fmt.Sprintf("%d. %s — %s", i+1, srcs[i], what))
	}
	a.mu.Lock()
	tc := a.cfg.Radio.Titles
	a.mu.Unlock()
	a.tt.mu.Lock()
	prio := a.tt.prio.Clone()
	a.tt.mu.Unlock()
	prio.StaticNames = a.staticNames(tc)
	chosen, song := prio.Choose(time.Now(), results, a.pinned())
	pinned := a.pinned()
	for i := range lines {
		if strings.EqualFold(srcs[i], pinned) {
			lines[i] += " ⭐ prioridad fijada"
		}
		if why := prio.Static(srcs[i]); why != "" {
			lines[i] += " — no cuenta: " + why
		} else if t := prio.Since(srcs[i]); !t.IsZero() {
			lines[i] += " (al aire desde las " + t.Format("15:04:05") + ")"
		}
	}
	why := "la última que entró al aire"
	if chosen >= 0 && strings.EqualFold(srcs[chosen], pinned) {
		why = "prioridad fijada"
	} else if pinned != "" {
		why = "la fijada no está al aire"
	}
	switch {
	case chosen >= 0 && song:
		lines = append(lines, fmt.Sprintf("Manda la fuente %d (%s): %s", chosen+1, why, results[chosen].Track.Title))
	case chosen >= 0:
		lines = append(lines, fmt.Sprintf("Manda la fuente %d (%s), que está en %s: se envía el texto de cuñas.", chosen+1, why, results[chosen].Track.Kind))
	default:
		lines = append(lines, "Ahora ninguna informa una canción: se envía el texto de cuñas y pausas.")
	}
	msg := strings.Join(lines, "\n")
	if ok == 0 {
		return "", errors.New(msg)
	}
	return msg, nil
}

// staticNames son los nombres que, si un Jazler los informa como canción, son un
// nombre fijo (satélite): el texto de cuñas, el nombre del stream y el de la radio.
func (a *App) staticNames(tc config.Titles) []string {
	a.mu.Lock()
	stream := a.cfg.Radio.StreamName
	a.mu.Unlock()
	return []string{tc.IdleText, stream, "Radio Club 25"}
}

// pinned es la fuente con prioridad fijada a mano ("" = automática).
func (a *App) pinned() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.Radio.Titles.Pinned
}

// resetTitleFile hace que el vigilante vuelva a leer el archivo (al cambiar de fuente).
func (a *App) resetTitleFile() {
	a.tt.mu.Lock()
	a.tt.fileMod, a.tt.fileSize, a.tt.remote, a.tt.remotePick = time.Time{}, 0, nil, ""
	a.tt.np.Status = ""
	a.tt.mu.Unlock()
}
