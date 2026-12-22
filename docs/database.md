# Base de datos

SQLite en `<DATA_DIR>/radioclub25.db` (en Docker: `./data/radioclub25.db`), modo WAL.
Esquema en `internal/repository/sqlite/migrations/`. Se aplica solo al arrancar
(`radioweb migrate` lo hace sin arrancar el servidor). La tabla `schema_migrations` registra
las aplicadas.

Convenciones: fechas con hora en RFC3339 UTC; fechas sin hora `YYYY-MM-DD`; importes en céntimos;
booleanos 0/1.

## Tablas

| Tabla | Para qué | Notas |
|---|---|---|
| `users` | personas que entran a los paneles | `role`: superadmin, admin, editor. Email único sin distinguir mayúsculas |
| `sessions` | sesiones abiertas | se guarda el SHA-256 del token, no el token |
| `settings` | ajustes de la radio (clave/valor) | claves en `domain.SiteSettings` |
| `frequencies` | frecuencias por ciudad (93.3 FM Huacho, 103.2 FM Barranca…); cada una es una emisora | `band` FM/AM; orden `sort_order`; la primera activa es la principal y reemplaza a `settings.frequency`. `source`: `local` (montaje `mount` en nuestro Icecast, único) o `external` (`stream_url`). Siempre hay al menos una (la crea el arranque) |
| `programs` | programación semanal | `weekday` 0=domingo; horas `HH:MM`; puede cruzar medianoche; `frequency_id` NULL = todas las frecuencias |
| `ads` | anuncios | `type`: banner, preroll_video, audio_spot; `position` solo banners |
| `ad_events` | medición | `type`: impression, click, complete, skip; `ip_hash` diario |
| `client` | datos del cliente (fila única id=1) | razón social, RUC, contacto |
| `plans` | membresías | precio en céntimos, límites (0 = sin límite) |
| `contracts` | contratos con un plan | el "vigente" más reciente controla la licencia |
| `payments` | pagos / cuotas | solo los `paid` cuentan para "pagado hasta" (`period_end` máximo) |
| `license` | política de bloqueo (fila única id=1) | gracia, nivel automático, bloqueo manual, último nivel |
| `audit_log` | auditoría | `user_id` 0 = sistema |
| `fm_advertisers` | anunciantes de la publicidad FM | `sector` (rubro) = grupo de competencia |
| `fm_campaigns` | campañas: las reglas de emisión | veces/día, franja, `days_mask` (bit 0 domingo), `position` any/first/last, `priority` 1–3, `frequency_id` |
| `fm_spots` | **versiones** (audios) de las campañas; las programa la PC del estudio | `campaign_id`, `weight`; las reglas son **copia** de su campaña (`SyncVersions` al guardarla); `sha256` del archivo |
| `fm_spot_airplays` | emisiones reales de cuñas FM (comprobante) | `play_uuid` único (reenviar no duplica); copia anunciante y nombre |
| `studio_stations` | PC del estudio de cada frecuencia (clave `frequency_id`) | SHA-256 del token, último heartbeat, modo, lo que suena. Reemplaza a `studio_state` (migración 0004). Desde 0009 también el latido de Club25 Emisor (mismo token): `emisor_last_seen`, `emisor_version`, `emisor_status_json` |
| `emisor_releases` | versiones publicadas de Club25 Emisor (migración 0008) | `version` única, `sha256`, `size`, `notes`; el `.exe` está en `DATA_DIR/emisor/<id>/` (no es público). Contacto del proveedor: claves `provider_phone` y `provider_url` de `settings`. Instalador para PC nuevas: clave `emisor_installer` de `settings` (JSON con versión, sha256, tamaño) y archivo en `DATA_DIR/emisor/instalador/` |

## Relaciones

```
users 1─* sessions
ads 1─* ad_events                (borrar anuncio borra sus eventos)
plans 1─* contracts               (no se puede borrar un plan con contratos)
contracts 1─* payments            (borrar contrato borra sus pagos)
fm_spots 1─* fm_spot_airplays     (borrar cuña deja spot_id en NULL: el comprobante se conserva)
fm_advertisers 1─* fm_campaigns 1─* fm_spots (borrar campaña borra sus versiones; el comprobante se conserva)
frequencies 1─1 studio_stations  (borrar frecuencia borra su PC)
frequencies 1─* programs, fm_spots (no se puede borrar una frecuencia con programas o cuñas propias)
frequencies 1─* fm_spot_airplays (borrar frecuencia deja frequency_id en NULL)
```

## Copias de seguridad

`make backup` crea `backups/radioclub25-FECHA.tar.gz` con una copia consistente de la base
(`radioweb backup` usa `VACUUM INTO`) y la carpeta `uploads/`. Ver `docs/deployment.md`.
