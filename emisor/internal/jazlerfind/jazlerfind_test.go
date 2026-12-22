package jazlerfind

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFindRenamedFolderAndNewest(t *testing.T) {
	root := t.TempDir()
	old := Roots
	Roots = func() []string { return []string{root} }
	defer func() { Roots = old }()

	if _, err := Find(); err != ErrNotFound {
		t.Fatalf("sin Jazler = %v", err)
	}
	write := func(dir string, mod time.Time) string {
		p := filepath.Join(root, dir, "Exports", "NowOnAir.xml")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("<Schedule/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, mod, mod)
		return p
	}
	now := time.Now()
	write("Jazler RadioStar 2 viejo", now.Add(-time.Hour))
	nuevo := write("RADIO CLUB 25 (Jazler)", now)
	_ = os.MkdirAll(filepath.Join(root, "Otra cosa"), 0o755)
	if got, err := Find(); err != nil || got != nuevo {
		t.Fatalf("Find = %q, %v; quería la carpeta renombrada y más reciente %q", got, err, nuevo)
	}
	if n := len(Candidates()); n != 2 {
		t.Fatalf("candidatos = %d", n)
	}
}
