# Rutas HTTP

Todas se registran en `internal/transport/httpserver/router.go`.

## Web pública (se cortan con bloqueo total → 503 "servicio suspendido")

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/` | portada: reproductores de radio y TV, programación de hoy, banners |
| GET | `/programacion` | programación semanal |
| GET | `/contacto` | datos de contacto y mapa |
| GET | `/privacidad` | política de privacidad de la web y la app Android (la exige Google Play) |
| GET | `/ad/click/{id}` | registra clic y redirige al anunciante |

## API JSON (usada por `web/static/js/site.js` y la app Android de `android/`, sin CSRF)

### `GET /api/status`
```json
{
  "radio": {"online": true, "listeners": 12, "title": "Artista - Canción", "bitrate": 128},
  "tv": {"online": false, "viewers": 0},
  "on_air": {"title": "Mañanas Club", "host": "DJ", "start": "06:00", "end": "09:00", "image": ""},
  "stations": [
    {"id": 1, "city": "Huacho", "label": "93.3 FM", "external": false, "online": true, "listeners": 12,
     "title": "Artista - Canción", "on_air": {"title": "Mañanas Club", "host": "DJ", "start": "06:00", "end": "09:00", "image": ""}},
    {"id": 3, "city": "Huaral", "label": "105.4 FM", "external": true, "online": null, "listeners": null,
     "title": "", "on_air": null}
  ]
}
```
`stations` tiene una entrada por frecuencia activa, en orden (la web muestra un reproductor por
cada una). De un servidor externo no se sabe si está al aire ni cuántos escuchan: `null`.
`radio` y `on_air` son los de la frecuencia principal (compatibilidad). `on_air` es `null` si no
hay programa. Se cachea 5 s en el servidor. Si la PC del estudio de una frecuencia informó lo que
suena hace menos de 2 minutos, su `title` es ese título (ver API del estudio).

### `GET /api/ads/preroll?kind=video|audio`
- `204` si no hay anuncio (o la licencia desactivó la publicidad).
- `200`:
```json
{"id": 3, "url": "/uploads/ads/ab12.mp4", "skip_after": 5, "has_link": true,
 "click_url": "/ad/click/3", "interval_min": 30}
```

### `POST /api/ads/event`
Cuerpo JSON (acepta `text/plain` para `navigator.sendBeacon`):
`{"ad_id": 3, "type": "impression" | "complete" | "skip"}` → `204`.
Los clics se registran solo en `/ad/click/{id}`.

### `GET /api/app/config`
Configuración de la app Android (`android/`). Pública y de solo lectura; la app la pide cada vez
que se abre, así un cambio en el panel se ve sin publicar una versión nueva. Sale de Admin →
Marca y contacto (incluida la sección «App Android»), Admin → Streams y Admin → Frecuencias.
Handler: `public.APIAppConfig`.
```json
{
  "name": "Radio Club 25", "slogan": "La música que va contigo", "about": "…",
  "categories": ["Música", "Noticias"],
  "logo_url": "/static/img/brand/logo.svg", "icon_url": "/static/img/brand/isotipo.svg",
  "colors": {"navy": "#0A1A6B", "royal": "#223CB8", "red": "#FF1E1E", "orange": "#FF961E"},
  "radio_enabled": true,
  "stations": [
    {"id": 1, "label": "93.3 FM", "city": "Huacho", "listen_url": "/radio", "external": false},
    {"id": 3, "label": "105.4 FM", "city": "Huaral", "listen_url": "https://stream.ejemplo.pe/huaral", "external": true}
  ],
  "tv": {"enabled": true, "hls_url": "/hls/tv/index.m3u8"},
  "contact": {"phone": "", "whatsapp": "", "email": "", "address": "", "office_hours": ""},
  "social": {"facebook": "", "instagram": "", "tiktok": "", "youtube": "", "x": ""},
  "app_colors": {"bg": "#3A0A4B", "bg2": "#1E0526", "card": "#6A1B9A", "accent": "#FF961E", "play": "#FF1E1E", "text": "#FFFFFF"},
  "app": {"notice": "", "notice_url": "", "min_version": 0, "play_store_url": "", "privacy_url": "/privacidad",
          "apk_url": "/uploads/app/….apk", "apk_version": "1.0.0"},
  "status_url": "/api/status"
}
```
- Las URL relativas se resuelven contra la URL base con la que se compiló la app; las externas
  vienen completas.
- `stations`: frecuencias activas en orden (la primera es la principal); vacía si la radio está
  apagada en Streams. El `id` coincide con el de `stations` en `/api/status`.
- `tv.enabled` es falso si la TV está apagada en Streams o el plan no incluye TV.
- `app_colors`: colores propios de la app (fondo arriba/abajo del degradado, tarjetas, avisos,
  botón de play, textos), aparte de `colors` (los de la web). Desde la versión con colores propios
  la app usa solo `app_colors`.
- `app.apk_url` / `app.apk_version`: APK de descarga directa (subido en el panel o enlace externo);
  la app lo usa para «Actualizar» si no hay enlace de Google Play.
- `app.privacy_url`: la del panel o, si está vacía, `/privacidad` (página propia de la web).
- `app.min_version`: `versionCode` mínimo; una app más antigua pide actualizar (0 = sin mínimo).
- El estado en vivo (al aire, oyentes, lo que suena) no va aquí: está en `/api/status`.
- Cabecera `Cache-Control: no-cache`. Con bloqueo total responde `503 {"error":"suspended"}`.

## API del estudio (`/api/studio/*`, la usa la PC con Club25 Estudio)

Contrato entre el servidor y el programa de automatización de la PC de la radio (`estudio/`).
Handlers en `internal/transport/httpserver/studioapi`, lógica en `internal/service/studio`.
**Si cambia algo aquí, actualice también el cliente de `estudio/` y sus tests.**

- **Una PC por frecuencia:** cada frecuencia tiene su token. El token identifica la frecuencia:
  `config` devuelve su ciudad y su montaje, `spots` y `programs` traen los suyos más los de
  «todas», y `heartbeat`, `nowplaying` y `airplays` se guardan en esa frecuencia.
- **Autenticación:** cabecera `Authorization: Bearer c25s_<64 hex>`. El token se genera en
  Admin → Estudio (PC) para cada frecuencia, se muestra una sola vez y el servidor solo guarda su SHA-256.
  Sin token válido: `401 {"error":"unauthorized"}` con `WWW-Authenticate: Bearer realm="studio"`.
- **Licencia:** con bloqueo total responde `503 {"error":"suspended"}` (Icecast también rechaza
  la fuente). La PC debe seguir sonando por FM y mostrar "servicio web suspendido".
- **Formato:** JSON UTF-8; fechas RFC 3339 en UTC; duraciones en milisegundos. Sin CSRF.
- **Errores:** `400 {"error":"invalid","field":"mode","message":"Modo inválido"}`,
  `400 {"error":"bad_json",…}`, `415 {"error":"content_type"}` (si se envía un Content-Type que
  no es `application/json`), `500 {"error":"internal"}`.

### `GET /api/studio/config`
```json
{
  "station": {"name": "Radio Club 25", "frequency": "103.2 FM", "frequency_id": 2, "city": "Barranca",
              "frequencies": [{"id": 1, "city": "Huacho", "frequency": "93.3", "band": "FM", "label": "93.3 FM"},
                              {"id": 2, "city": "Barranca", "frequency": "103.2", "band": "FM", "label": "103.2 FM"}],
              "slogan": "La música que va contigo",
              "timezone": "America/Lima", "latitude": -11.1067, "longitude": -77.605},
  "icecast": {"host": "radioclub25peru.com", "port": 8010, "mount": "/radio-barranca",
              "user": "source", "password": "…", "radio_enabled": true, "source": "local",
              "stream_name": "Radio Club 25 103.2 FM · Barranca", "description": "La música que va contigo",
              "website": "https://radioclub25peru.com", "genre": "Variado", "idle_title": "Radio Club 25"},
  "tv": {"enabled": true, "url": "rtmp://radioclub25peru.com:1935/tv", "user": "emisora", "pass": "…",
         "host": "radioclub25peru.com", "rtmp_port": 1935, "srt_port": 8890, "path": "tv",
         "shared": true, "primary": false},
  "server_time": "2026-11-08T17:00:00Z"
}
```
`station.frequency`, `city` y `icecast.mount` son los de la frecuencia del token; `frequencies` son
todas las activas en orden. Si el audio de esa frecuencia sale de un servidor externo
(`icecast.source = "external"`), `host` y `mount` van vacíos y la PC conserva el servidor que tenga
configurado.
`icecast.password` es la contraseña de fuente (vacía si la frecuencia es externa): se envía solo por
HTTPS y con el token de esa frecuencia, para que la PC quede lista sin escribir nada; Club25 Emisor la
guarda cifrada (DPAPI). `stream_name`, `description`, `website` y `genre` son los datos que ven los
reproductores; `idle_title` es el texto para cuñas y pausas.
`tv.shared` = la TV es un solo canal para todas las frecuencias; `tv.primary` = esta es la frecuencia
principal (la primera activa), la única que debería enviarla. Club25 Emisor marca «Emitir» de la TV
solo si `primary` es true.
`tv` es para el modo TV del Estudio: la dirección RTMP de publicación y el usuario y la clave de
Ajustes → Streams. Esta clave **sí** se envía (solo por HTTPS y con el token de estudio), para que no
haya que copiarla en cada PC; la PC la guarda cifrada y la renueva si cambia en el panel.
Coordenadas: variables `STATION_LAT` / `STATION_LON`.

### `GET /api/studio/spots`
Cuñas FM activas y no vencidas (incluye las que empiezan en el futuro, para programar con
antelación). Responde `ETag`; con `If-None-Match` igual devuelve `304` sin cuerpo.
```json
{"spots": [{
  "id": 7, "advertiser": "Ferretería El Sol", "name": "Verano 20 s",
  "url": "https://radioclub25peru.com/uploads/fm/3f9a….mp3",
  "sha256": "e3b0c442…", "duration_ms": 20000,
  "starts_at": null, "ends_at": "2026-12-31T05:00:00Z",
  "plays_per_day": 6, "hour_from": 7, "hour_to": 13,
  "updated_at": "2026-11-08T16:55:10Z",
  "campaign_id": 3, "weight": 2, "days": 62, "position": "first", "priority": 1, "sector": "ferretería"
}]}
```
- Cada entrada es una **versión** (un audio) de una **campaña**; las reglas (veces por día, franja,
  `days` = máscara bit 0 domingo … bit 6 sábado, `position` any/first/last, `priority` 1 alta … 3 baja,
  `sector` = rubro del anunciante) son las de su campaña. Las veces por día son **de la campaña**:
  la PC agrupa por `campaign_id` y rota las versiones según `weight`.
- **Compatibilidad:** sin `?v=2` se envía **una versión por campaña** (la de más peso), para que un
  Club25 Estudio anterior a 1.2 no duplique las emisiones. Estudio 1.2+ pide `?v=2`.
- `hour_from`/`hour_to`: franja en hora local de la radio, `[hour_from, hour_to)`; `0`–`24` = todo el día.
- `duration_ms` = 0 si no se conoce (la PC la mide al descargar).
- La PC descarga `url` (pública), verifica `sha256` y descarta el archivo si no coincide.

### `GET /api/studio/programs`
```json
{"programs": [{"id": 1, "title": "Mañanas Club", "host": "DJ", "weekday": 1, "start": "06:00", "end": "09:00"}]}
```
`weekday` 0 = domingo. Solo programas activos. Un programa puede cruzar la medianoche (`end` < `start`).

### `POST /api/studio/heartbeat`
Cada ~30 s (y enseguida después de ejecutar una orden del panel). Cuerpo:
`{"version": "0.1.0", "mode": "auto" | "assisted" | "live", "encoder": {…}, "status": {…}}`
(`encoder` es libre, máx. 2 KB; p. ej. `{"connected": true, "kbps": 128, "retries": 0, "dropped": 0}`).
`status` (opcional, máx. 16 KB) es el estado completo de la PC (`domain.StudioReport`): `running`, `waiting`,
`now`, `next_break`, `left_today_s`, `silence_for_s`, `audio_error`, `warnings[]`, `queue[]` (lo que suena y lo
que viene: `id`, `at`, `title`, `artist`, `kind`, `hard`, `playing`), `web`/`tv`/`logger`/`rds`
(`enabled`, `connected` o `recording`, `error`), `update` (`latest`, `available`) y `backup_at`. Con él el panel
arma las **alarmas** (`StudioState.Alarms`: sin señal, detenida, silencio, error de audio, poca playlist, web o
TV caídas, grabador, RDS, sin respaldo en 2 días) y el **control remoto**.
Respuesta: `{"ok": true, "server_time": "…"}`. El panel muestra la PC "Sin conexión" tras 3 min sin señal.

### `GET /api/studio/commands`
Órdenes del control remoto del panel (Panel → Control remoto), pendientes y de los últimos 2 minutos; cada
una se entrega **una sola vez** (las vencidas se descartan). La PC lo pide cada 5 s.
```json
{"commands": [{"id": 7, "kind": "move", "arg": "42 -1", "created_at": "2026-11-11T15:00:00Z"}]}
```
`kind`: `next`, `start`, `stop`, `mode` (`arg` auto/assisted/live), `move` (`arg` "<id> <-1|1>"),
`remove` (`arg` id del elemento), `tv` (`arg` on/off).

### `POST /api/studio/commands/{id}/done`
`{"ok": true, "result": "elemento quitado"}` → `204`. El panel muestra el resultado.

### `POST /api/studio/backup`
Copia diaria de la base de la PC: el archivo `.db` comprimido con gzip en el cuerpo (máx. 100 MB) y la
cabecera `X-Backup-Name: estudio-AAAAMMDD.db` → `204`. Se guarda en `data/studio-backups/<frecuencia>/` (las
últimas 14; entran en el respaldo del servidor, no se publican).

### `POST /api/studio/nowplaying`
Cuerpo: `{"artist": "Grupo 5", "title": "Motor y motivo", "kind": "music", "ends_at": "…"}` → `204`.
`kind`: `music`, `spot`, `jingle`, `voice`, `live`… (texto libre, máx. 20). `ends_at` es opcional.
`/api/status` usa este título en lugar del de Icecast durante 2 minutos (si la radio está en línea).

### `POST /api/studio/airplays`
Emisiones reales de cuñas (as-run). Lote de hasta 500. La PC guarda una cola local si no hay red
y la reenvía; reenviar no duplica (`play_uuid` único).
```json
{"airplays": [{"spot_id": 7, "aired_at": "2026-11-08T15:00:03Z", "duration_ms": 20010,
               "complete": true, "play_uuid": "5f0c2b9e-1d2a-4c3b-9e8f-000000000001"}]}
```
Respuesta:
```json
{"received": 1, "inserted": 1, "ignored": 0, "rejected": []}
```
- `ignored`: ya registradas o de cuñas que ya no existen. La PC puede borrarlas de su cola.
- `rejected`: `play_uuid` con datos inválidos (uuid fuera de `[A-Za-z0-9-]{8,64}`, `aired_at` más de
  10 min en el futuro o de hace más de un año, duración fuera de 0–3 600 000). No deben reenviarse.
- `complete`: lo decide la PC (sonó ≥ duración − 0,5 s).

## API de Club25 Emisor (`emisor/`)

Club25 Emisor usa el **mismo token** que Club25 Estudio (Admin → Estudio (PC), uno por frecuencia),
con las mismas reglas: `Authorization: Bearer <token>`; sin token válido → `401 {"error":"unauthorized"}`;
con bloqueo total de licencia → `503 {"error":"suspended"}`. Al **generar un token nuevo** o
**revocarlo**, el anterior deja de valer al instante para los dos programas (se busca por su SHA-256
en cada pedido, sin caché). El emisor lo nota en su siguiente latido (≤ 1 min): se bloquea y detiene
la emisión.

### `GET /api/emisor/provider` (público, sin token ni bloqueo de licencia)
Contacto del proveedor que el emisor muestra cuando no está autenticado:
`{"phone":"9488933154","url":"https://sehuacho.com/radio"}` (de fábrica; se cambia en Superadmin → Club25 Emisor).

### `GET /api/studio/emisor`
Autenticación del emisor y última versión publicada:
```json
{"ok": true,
 "station": {"name": "Radio Club 25", "frequency": "93.3 FM", "frequency_id": 1, "city": "Huacho"},
 "provider": {"phone": "9488933154", "url": "https://sehuacho.com/radio"},
 "latest": {"version": "1.5.0", "sha256": "…", "size": 12944384, "notes": "…", "published_at": "2026-11-18T06:04:00Z"}}
```
`latest` es `null` si no hay versiones publicadas.

### `GET /api/studio/emisor/download`
El `.exe` de la última versión (cabeceras `X-Emisor-Version` y `X-Emisor-SHA256`). El emisor verifica
tamaño y SHA-256 antes de instalarlo. 404 si no hay versiones.

### `POST /api/studio/emisor/heartbeat`
Latido del emisor (cada minuto y al cambiar el estado de una salida). Se guarda aparte del de Club25
Estudio, así Admin → Monitoreo del estudio muestra qué programa da señal (Estudio, Emisor o ambos):
```json
{"version": "1.5.0",
 "status": {"radio": {"state": "en_vivo", "bitrate_kbps": 128, "message": "", "target": "radio.pe:8010/radio"},
            "tv": {"state": "detenido"}, "now_playing": "Grupo 5 - Motor y motivo"}}
```
`state`: `detenido`, `conectando`, `en_vivo` o `reconectando`. Respuesta `200 {"latest":"1.5.3"}` con la versión
publicada más alta (`""` si no hay): el emisor se entera de una actualización en un minuto. `400` si falta la versión.
Una señal anterior al token vigente (token regenerado o revocado después) no cuenta como conectada.

### `PUT /api/studio/emisor/config` · `GET /api/studio/emisor/config`
Copia de la configuración del emisor (JSON, hasta 256 KB). El servidor borra cualquier campo
`password`, `token` o `pass` antes de guardarla en `data/studio-backups/<frecuencia>/emisor-config-*.json`
(quedan las 30 últimas). `GET` devuelve la última, con la fecha en `X-Saved-At`; 404 si no hay.

## Internas (nginx devuelve 404 desde Internet)

| Método | Ruta | Quién la llama | Respuesta |
|---|---|---|---|
| POST | `/internal/mediamtx/auth?token=…` | MediaMTX (authMethod http) | 200 permitido / 401 denegado |
| POST | `/internal/icecast/source?token=…` | Icecast (stream_auth) | cabecera `icecast-auth-user: 1` si se permite |
| GET | `/internal/gate/radio` | nginx (auth_request) | 204 permitido / 403 denegado |

`token` = `INTERNAL_TOKEN` del `.env`.

## Paneles (HTML, sesión + CSRF)

- `/login`, `/logout`
- `/admin/…` (editor+): resumen, `ads`, `stats`, `stats.csv`, `fm-spots` (cuñas FM),
  `fm-spots/report` y `fm-spots/report.csv` (comprobante de emisión), `programs`, `password`;
  (admin+): `settings`, `streams`, `studio` (token y estado de la PC de cada frecuencia:
  `POST /admin/studio/{frecuencia}/token` y `/token/revoke`), `users`. Editor+: `frequencies`.
- `/superadmin/…` (superadmin): `client`, `plans`, `contracts`, `payments`, `license`, `audit`,
  `emisor` (Club25 Emisor: contacto del proveedor `POST /superadmin/emisor/provider`; publicar una versión
  `POST /superadmin/emisor/releases`, multipart con `version`, `notes` y `file` = el `.exe`; borrar
  `POST /superadmin/emisor/releases/{id}/delete`).

## Archivos

- `GET /static/…` archivos del repositorio (`web/static`), caché 1 día.
- `GET /uploads/…` archivos subidos (`<DATA_DIR>/uploads`), sin listado de carpetas.
- `GET /healthz` → `ok` (healthcheck de Docker).
