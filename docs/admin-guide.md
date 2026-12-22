# Guía del panel de la radio

Entrar en **https://radioclub25peru.com/login** con su email y contraseña.

## Organización del menú
| Apartado | Pantallas |
|---|---|
| Resumen | estado de la radio, la TV y las PC del estudio |
| **Emisión** | Frecuencias · Programación · Streams (radio y TV)* · Monitoreo del estudio* · Control remoto |
| **Publicidad** | Publicidad web · Publicidad FM · Estadísticas · Ajustes de publicidad* |
| **Personalización*** | Marca e identidad · Contacto y redes |
| **App Android*** | App, colores y APK |
| **Accesos y seguridad*** | Tokens y claves · Usuarios |
| Superadmin | (solo el proveedor) cliente, planes, contratos, pagos, licencia, auditoría |

\* solo administradores. Cada página de ajustes tiene su propio botón **Guardar cambios** y solo
guarda lo de esa página.

## Roles
- **Administrador**: todo el panel de la radio.
- **Editor**: publicidad, estadísticas y programación.

## Resumen
Estado de la radio y la TV (en vivo / fuera del aire, oyentes, espectadores), anuncios vigentes,
programa al aire y anuncios más vistos de la semana.

## Publicidad
Tres tipos:

| Tipo | Dónde aparece | Archivo |
|---|---|---|
| **Banner** | en la web: cabecera, lateral, entre secciones o pie | JPG, PNG, WEBP o GIF. 970×250 (horizontal) o 300×250 / 300×600 (lateral) |
| **Pre-roll de video** | antes de la TV en vivo, al pulsar reproducir | MP4 (H.264) o WEBM, 10–30 s |
| **Cuña de audio** | antes de la radio, al pulsar reproducir | MP3 o AAC |

Campos:
- **Enlace**: a dónde va el oyente al hacer clic (opcional).
- **Desde / Hasta**: el anuncio solo sale en esas fechas. Vacío = siempre.
- **Peso**: si hay varios anuncios en el mismo lugar, uno con peso 3 sale 3 veces más que uno
  con peso 1.
- **Saltar a los N segundos**: para pre-roll y cuñas. 0 = no se puede saltar.
- **Activo**: desmarcar para pausarlo sin borrarlo.

Estados en la lista: **Al aire**, **Fuera de fecha** (activo pero fuera de su rango), **Pausado**.

En **Marca y contacto → Publicidad** se fija cada cuántos minutos, como mínimo, un mismo oyente
vuelve a ver/oír publicidad previa.

## Publicidad FM
Publicidad que suena **en la emisión de radio**, no en la web. La PC del estudio (Club25 Estudio)
la descarga sola y arma las tandas con estas reglas.

- **Anunciantes**: nombre y **rubro** (p. ej. «banca», «telefonía»). Dos anunciantes del mismo rubro
  (competidores) **nunca** suenan en la misma tanda.
- **Campañas**: anunciante, nombre, **veces por día**, **franja** (p. ej. 07:00–13:00), **días de la
  semana**, vigencia, **posición** en la tanda (cualquiera, primera o última), **prioridad** (alta, normal
  o baja: si no hay espacio, cede la baja) y **frecuencia** (todas o una ciudad).
- **Versiones**: los audios de una campaña. Si hay varios, se turnan según su **peso** (peso 2 suena el
  doble). Las veces por día son de la campaña, no de cada versión. Una versión se puede pausar sola.
- La columna **Hoy** compara lo emitido con lo que ya debía haber sonado. Si una campaña va atrasada,
  aparece un aviso en el **Resumen**; la PC repone lo que no salió en las siguientes tandas de su franja.

**Comprobante y cumplimiento**: elija fechas, anunciante y frecuencia. Arriba, el **cumplimiento por
campaña** (programadas, emitidas, completas, faltantes y %); abajo cada emisión con fecha, hora,
duración y si sonó completa. **Descargar CSV** lo abre en Excel. Borrar una campaña o una versión no
borra su historial.

## Estadísticas
Elija el rango de fechas. Por anuncio: impresiones, clics, CTR (clics ÷ impresiones),
completados y saltados. **Descargar CSV** abre en Excel.

## Programación
Programas por día y hora. El que esté en horario aparece como **Al aire** en el reproductor.
Si un programa termina después de medianoche (22:00 a 02:00), póngalo en el día en que empieza.
**Frecuencia:** «Todas» (lo normal) o una ciudad si ese programa solo se emite allí; sale en el
reproductor de esa frecuencia y en la programación de la web con la ciudad al lado.

## Frecuencias
Las frecuencias de la radio por ciudad, por ejemplo **93.3 FM** en Huacho, **103.2 FM** en Barranca
y **105.4 FM** en Huaral. Escriba la ciudad, solo el número de la frecuencia y la banda (FM o AM).
Con las flechas ↑ ↓ cambia el orden en que se muestran. La **primera activa es la principal**: sale
en el título de la web y junto al logo. Desmarque «Mostrar en la web» para ocultar una sin borrarla.

Cada frecuencia tiene **su propio reproductor** en la web y su **audio**:
- **Nuestro servidor:** la PC de esa ciudad emite a su propio montaje (`/radio-barranca`…). Déjelo
  vacío y se crea solo. La web muestra si está en vivo y cuántos escuchan.
- **Servidor externo:** pegue la URL del stream (mejor `https://`).

Cada frecuencia tiene también **su PC del estudio** (token en Estudio (PC)). No se puede borrar la
última frecuencia ni una que tenga programas o cuñas propias (páselos antes a «Todas» o a otra).

## Personalización → Marca e identidad (administrador)
Nombre, frecuencia (solo si no hay ninguna en Frecuencias), eslogan, categorías, texto "quiénes
somos", **logo**, **isotipo** (favicon), imagen de fondo y **colores de la web** (con enlace para
volver al original). Los cambios se ven al instante en la web.

## Personalización → Contacto y redes (administrador)
Teléfono, WhatsApp, email, dirección, horario, mapa de Google y redes sociales.

## Publicidad → Ajustes de publicidad (administrador)
Minutos entre pre-roll/cuñas de la web para un mismo oyente (0 = cada vez que pulsa reproducir).

## App Android → App, colores y APK (administrador)
Aviso que muestra la app, versión mínima, enlace de Google Play, política de privacidad y
**colores de la app** (fondo con degradado, tarjetas, avisos, botón de play y textos), que son
**aparte de los de la web**: cambiar unos no cambia los otros. La app los toma la próxima vez que
se abre. En **Descarga (APK y Google Play)** se sube el archivo **.apk** (o se pega un enlace) y su
versión: el pie de todas las páginas muestra «Descarga la app» con el botón de Google Play y/o el
de descarga directa del APK. Sin ninguno de los dos no se muestra nada; para quitar el botón del
APK, borre su enlace y guarde. Suba siempre el APK **de release firmado**.

### App instalable desde la web (sin Google Play)
La web muestra siempre el botón **Instalar app** (arriba y en el pie). Instala la página como una
aplicación con su icono y su propia ventana (PWA): en Chrome y Edge abre el diálogo del navegador;
en iPhone y otros navegadores muestra los pasos. Toma nombre, eslogan y colores de **Marca e
identidad**. No necesita Google Play ni un APK, y cada cambio de la web le llega sola.
En teléfonos sale además una franja fija bajo la cabecera con el botón **Instalar**; el oyente puede
cerrarla y no vuelve a verla en 7 días.

El **botón flotante de WhatsApp** usa el número de **Contacto y redes**; si se deja vacío, no aparece.

## Emisión → Streams (radio y TV) (administrador)
Datos para configurar la PC emisora y OBS (ver `docs/streaming.md`), estado de las señales y
mostrar u ocultar la radio o la TV en la web.
- **Radio por frecuencia**: cada ciudad con **su punto de montaje** (`/radio`, `/radio-barranca`…),
  si está en vivo, oyentes, lo que suena, qué programa le da señal y su URL para oyentes. Servidor,
  puerto, usuario y contraseña son los mismos para todas.
- La **TV es un solo canal** para todas las frecuencias: se envía desde una sola PC.
- **Conflictos**: si una PC emite la radio al montaje de otra ciudad, o dos PC mandan la TV a la vez,
  sale un aviso rojo aquí, en el inicio del panel y en Monitoreo del estudio. Se arregla con el token
  de la frecuencia correcta y «Traer datos del panel» en esa PC.

## Emisión → Descargar Club25 Emisor (administrador)
El instalador del programa para emitir desde la PC de cada ciudad (trae ffmpeg) y los pasos: token de
la frecuencia → instalar → pegar la dirección del panel y el token. El programa carga solo el
servidor, el montaje de esa ciudad, el usuario, la contraseña y los datos de la TV.

## Emisión → Monitoreo del estudio (administrador)
Una PC por frecuencia: conexión, versión, modo, lo que suena, automatización, emisión a la web,
grabador, RDS, respaldos y problemas recientes.

## Accesos y seguridad → Tokens y claves (administrador)
Todo lo que permite conectarse a la emisión desde fuera del panel:
- **Token de la PC del estudio** de cada frecuencia: *Generar token* lo muestra **una sola vez**
  para pegarlo en el Club25 Estudio de esa ciudad. Generar uno nuevo o **Revocar** deja sin acceso
  al anterior (por ejemplo, si cambia de PC).
- **Publicación de la TV (OBS)**: usuario y clave nueva.
- **Fuente de la radio (Icecast)**: usuario y contraseña (se define en el servidor).
- **Club25 Emisor**: acceso a **Emisión → Descargar Club25 Emisor** (también en el menú), con el
  botón *Descargar el instalador de Club25 Emisor* para la PC de una ciudad nueva. Es un solo archivo con el programa y `ffmpeg.exe`: se instala con Siguiente → Siguiente,
  sin permisos de administrador, y deja un acceso directo en el escritorio. Luego se conecta con la
  dirección del panel y el token de esa frecuencia. Si el superadmin todavía no subió un instalador,
  el botón descarga solo el `.exe` y hay que poner `ffmpeg.exe` en la misma carpeta.

## Accesos y seguridad → Usuarios (administrador)
Crear administradores y editores, desactivarlos o cambiar su contraseña.

## Avisos del servicio
- **Pago pendiente** (amarillo): hay un pago vencido; regularice antes de que termine el periodo
  de gracia.
- **Servicio restringido** (rojo): el panel queda en solo lectura (y, según el caso, se desactiva
  la publicidad). Contacte al proveedor.
