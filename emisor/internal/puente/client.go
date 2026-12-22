package puente

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// client es el cliente del emisor hacia el puente: corto, porque se consulta
// cada segundo y medio y no debe trabar el envío de títulos.
var client = &http.Client{Timeout: 4 * time.Second}

// NormalizeURL completa lo que escribe el operador: «192.168.1.20» →
// «http://192.168.1.20:8765». Devuelve error si no se entiende.
func NormalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("Escriba la dirección del Puente Jazler (la muestra el puente en la PC de Jazler, por ejemplo http://192.168.1.20:8765).")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("Dirección del Puente Jazler no válida: %q", raw)
	}
	if u.Port() == "" {
		u.Host = u.Hostname() + ":" + strconv.Itoa(DefaultPort)
	}
	u.Path, u.RawQuery, u.Fragment = "", "", ""
	return u.String(), nil
}

// Fetch pide NowOnAir.xml al puente. Con etag igual al del archivo, devuelve
// notModified sin datos. Los errores vienen explicados para el operador.
func Fetch(ctx context.Context, base, etag string) (data []byte, newEtag string, notModified bool, err error) {
	b, err := NormalizeURL(base)
	if err != nil {
		return nil, "", false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b+"/nowonair.xml", nil)
	if err != nil {
		return nil, "", false, err
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	req.Header.Set("User-Agent", "Club25Emisor")
	res, err := client.Do(req)
	if err != nil {
		return nil, "", false, fmt.Errorf("No se pudo conectar con el Puente Jazler en %s (¿la PC de Jazler está encendida y el puente abierto?)", b)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		data, err = io.ReadAll(io.LimitReader(res.Body, 1<<20))
		if err != nil {
			return nil, "", false, err
		}
		return data, res.Header.Get("ETag"), false, nil
	case http.StatusNotModified:
		return nil, etag, true, nil
	case http.StatusServiceUnavailable:
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return nil, "", false, fmt.Errorf("Puente Jazler: %s", strings.TrimSpace(string(msg)))
	default:
		return nil, "", false, fmt.Errorf("El Puente Jazler en %s respondió %d (¿es la dirección correcta?)", b, res.StatusCode)
	}
}
