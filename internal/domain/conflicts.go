package domain

import (
	"regexp"
	"strings"
	"time"
)

// Conflictos entre las PC de las frecuencias (Huacho, Barranca…). Todas emiten al
// mismo Icecast con la misma contraseña, cada una a SU montaje, y la TV es un solo
// canal para todas. Si una PC emite al montaje de otra ciudad, o dos PC mandan la
// TV a la vez, una pisa a la otra: estas alarmas lo avisan en el panel.

// StationSignal es lo que se necesita de una frecuencia para buscar conflictos.
type StationSignal struct {
	FrequencyID int64
	City        string
	Mount       string // "" si la frecuencia usa un servidor externo
	State       *StudioState
}

var hostPortRe = regexp.MustCompile(`^[^/]*:\d+`)

// TargetMount saca el montaje de "servidor:puerto/montaje" (lo que informa Club25
// Emisor). Devuelve "" si no se puede leer.
func TargetMount(target string) string {
	m := hostPortRe.ReplaceAllString(strings.TrimSpace(target), "")
	if m == "" {
		return ""
	}
	if !strings.HasPrefix(m, "/") {
		m = "/" + m
	}
	return m
}

// tvActive indica si la PC de esta frecuencia está mandando la TV ahora (o intentándolo).
func tvActive(st *StudioState, now time.Time, online time.Duration) bool {
	if st == nil {
		return false
	}
	if st.EmisorOnline(now, online) {
		switch st.EmisorReport().TV.State {
		case "en_vivo", "conectando", "reconectando":
			return true
		}
	}
	return st.Online(now, online) && st.Report().TV.Connected
}

// SignalConflicts devuelve, por frecuencia, las alarmas de conflicto con otras
// frecuencias: una PC que emite la radio al montaje de otra ciudad (o a uno que
// no es el suyo) y dos o más PC que mandan la TV a la vez.
func SignalConflicts(stations []StationSignal, now time.Time, online time.Duration) map[int64][]Alarm {
	out := map[int64][]Alarm{}
	byMount := map[string]string{}
	for _, s := range stations {
		if s.Mount != "" {
			byMount[s.Mount] = s.City
		}
	}
	var tv []StationSignal
	for _, s := range stations {
		st := s.State
		if st == nil {
			continue
		}
		if st.EmisorOnline(now, online) && s.Mount != "" {
			r := st.EmisorReport().Radio
			if r.State != "" && r.State != "detenido" {
				if m := TargetMount(r.Target); m != "" && m != s.Mount {
					msg := "Club25 Emisor de " + s.City + " envía la radio a " + m
					if other, ok := byMount[m]; ok {
						msg += ", el montaje de " + other + ": pisa su señal"
					} else {
						msg += ", que no es de ninguna frecuencia"
					}
					out[s.FrequencyID] = append(out[s.FrequencyID],
						Alarm{AlarmCritical, msg + ". Debe ser " + s.Mount + " (Ajustes → Datos del panel → Traer datos del panel)."})
				}
			}
		}
		if tvActive(st, now, online) {
			tv = append(tv, s)
		}
	}
	if len(tv) > 1 {
		cities := make([]string, 0, len(tv))
		for _, s := range tv {
			cities = append(cities, s.City)
		}
		msg := "La TV es un solo canal y la están mandando " + strings.Join(cities, " y ") +
			" a la vez: una pisa a la otra. Desmarque «Emitir» de la TV en las PC que no deben enviarla."
		for _, s := range tv {
			out[s.FrequencyID] = append(out[s.FrequencyID], Alarm{AlarmCritical, msg})
		}
	}
	return out
}
