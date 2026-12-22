// Package jazlerfind encuentra el archivo de «lo que suena» de Jazler RadioStar 2
// (Exports\NowOnAir.xml) aunque la carpeta de Jazler tenga otro nombre o esté en
// otra unidad: mira las rutas de siempre y, si no está, cada carpeta de primer
// nivel de las unidades y de Archivos de programa. Si hay varios, elige el que
// Jazler escribió más recientemente. Lo usan Club25 Emisor y Puente Jazler.
package jazlerfind

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Default es donde lo deja una instalación normal.
const Default = `C:\Jazler RadioStar 2\Exports\NowOnAir.xml`

// ErrNotFound: no hay ningún NowOnAir.xml en los lugares conocidos.
var ErrNotFound = errors.New("no se encontró NowOnAir.xml de Jazler (carpeta Exports)")

// Roots son las carpetas donde se buscan instalaciones de Jazler (una por
// subcarpeta). En Windows: la raíz de cada unidad y Archivos de programa.
var Roots = func() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	var out []string
	for c := 'C'; c <= 'Z'; c++ {
		d := string(c) + `:\`
		if _, err := os.Stat(d); err == nil {
			out = append(out, d)
		}
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if v := os.Getenv(env); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Candidates devuelve todos los NowOnAir.xml encontrados (sin repetir).
func Candidates() []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if seen[p] {
			return
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			seen[p] = true
			out = append(out, p)
		}
	}
	if runtime.GOOS == "windows" {
		add(Default)
	}
	for _, root := range Roots() {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				add(filepath.Join(root, e.Name(), "Exports", "NowOnAir.xml"))
			}
		}
	}
	return out
}

// Find devuelve el NowOnAir.xml más reciente de los encontrados.
func Find() (string, error) {
	var best string
	var bestMod time.Time
	for _, p := range Candidates() {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if best == "" || st.ModTime().After(bestMod) {
			best, bestMod = p, st.ModTime()
		}
	}
	if best == "" {
		return "", ErrNotFound
	}
	return best, nil
}
