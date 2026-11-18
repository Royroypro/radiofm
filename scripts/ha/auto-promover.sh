#!/usr/bin/env bash
#
# auto-promover.sh — vigilante de RadioClub25 en el VPS (servicio rc25-auto-promover).
#
# Si la principal (A) deja de servir y no vuelve en GRACIA_SEG, promueve sola la
# primera reserva que pueda (CANDIDATOS, por defecto C y luego B) con promover.sh,
# exactamente como el botón "Promover" del panel HA.
#
# Por qué en el VPS: es quien reparte el tráfico (HAProxy) y ve a los tres nodos,
# así que hay un solo árbitro y nunca promueven dos reservas a la vez.
#
# Protección contra dos bases separadas (split-brain):
#   - Al promover, pone rc25_a en MAINT en HAProxy (web, Icecast y RTMP). Si A
#     vuelve con su base vieja, no recibe tráfico. Se reaplica en cada vuelta, así
#     sobrevive a un reload de HAProxy.
#   - Solo promueve UNA vez. Si la promovida también cae, avisa y no hace nada más:
#     esa decisión es manual.
#   - Si alguien promovió a mano (panel o promover.sh), lo adopta igual.
#   - Si la reserva no queda sirviendo, detiene su stack y prueba la siguiente.
# También repunta el SRT (DNAT UDP 8890 del VPS) al nodo promovido.
#
# Volver a A (failback): seguir "Failback" de scripts/ha/README.md y después
#   sudo rc25-auto-promover failback-listo
#
# Uso:
#   rc25-auto-promover [vigilar]    bucle (lo que corre systemd)
#   rc25-auto-promover estado       qué ve ahora
#   rc25-auto-promover failback-listo
#
# Configuración opcional en /etc/default/rc25-auto-promover (ver abajo).
set -uo pipefail

SOCK=/run/haproxy-master.sock
ESTADO_DIR=/var/lib/rc25-auto
PRINCIPAL_F=$ESTADO_DIR/principal   # letra promovida; sin archivo = A es la principal
PAUSA_F=$ESTADO_DIR/pausa           # si existe, vigila pero no promueve
SSH_KEY=/root/.ssh/id_ed25519
INTERVALO=10                        # segundos entre vueltas
GRACIA_SEG=120                      # cuánto tiempo sin nadie sirviendo antes de promover
CANDIDATOS="c b"                    # orden de preferencia de las reservas
NOTIFICAR=""                        # comando opcional; recibe el mensaje como $1
[ -f /etc/default/rc25-auto-promover ] && . /etc/default/rc25-auto-promover

BACKENDS="radioclub25_nodes radioclub25_icecast radioclub25_rtmp"
EDGE_PORT=8125

ip_de()   { case "$1" in a) echo 10.10.0.2 ;; b) echo 10.10.0.3 ;; c) echo 10.10.0.4 ;; esac; }
repo_de() { case "$1" in a) echo /home/lima/sehuacho/radioclub25 ;; b) echo /home/oyon/sehuacho/radioclub25 ;; c) echo /home/server3/sehuacho/radioclub25 ;; esac; }
dest_de() { case "$1" in a) echo lima@10.10.0.2:1522 ;; b) echo oyon@10.10.0.3:1522 ;; c) echo server3@10.10.0.4:22 ;; esac; }
srt_de()  { case "$1" in b) echo 8900 ;; *) echo 8890 ;; esac; }   # B tiene otro MediaMTX en 8890

log() { echo "[$(date '+%F %T')] $*"; }
avisar() {
  log "AVISO: $*"
  [ -n "$NOTIFICAR" ] && $NOTIFICAR "RadioClub25: $*" >/dev/null 2>&1 &
}

# nodo LETRA "comando" — SSH como el usuario del nodo (misma llave que el panel HA).
nodo() {
  local d; d="$(dest_de "$1")"; shift
  ssh -i "$SSH_KEY" -p "${d##*:}" -o BatchMode=yes -o ConnectTimeout=8 \
      -o StrictHostKeyChecking=accept-new "${d%:*}" "$*"
}

hap() { printf '@1 %s\n' "$*" | socat -t5 stdio "$SOCK" 2>/dev/null; }

# estado_srv BACKEND SERVER → UP, DOWN, MAINT, … (campo 18 de show stat)
estado_srv() { hap "show stat" | awk -F, -v b="$1" -v s="$2" '$1==b && $2==s && !v {split($18,a," "); v=a[1]} END {print v}'; }

# servido_por → letra del nodo que HAProxy usa para la web ahora (vacío si nadie).
servido_por() {
  local n
  for n in a b c; do
    [ "$(estado_srv radioclub25_nodes "rc25_$n")" = UP ] && { echo "$n"; return; }
  done
}

edge_ok() { [ "$(curl -s -o /dev/null -m 4 -w '%{http_code}' "http://$(ip_de "$1"):$EDGE_PORT/healthz")" = 200 ]; }

# El MAINT del socket es de RUNTIME y un `systemctl reload haproxy` lo BORRA.
# HAProxy es compartido (kipu-ha reescribe su backend y recarga en cada failover o
# reintegración), así que cada recarga ajena devolvía rc25_a a UP y hasta
# INTERVALO segundos después no se volvía a poner en MAINT: en esa ventana A
# servía EN PARALELO con la promovida y se escribían dos SQLite separadas.
# Medido el 18-nov: recargas de kipu-ha a las 10:33:24, 10:34:55 y 10:52:02, cada
# una seguida de "la promovida (C) no está sirviendo (ahora: a)".
# Por eso el bloqueo se escribe TAMBIÉN en haproxy.cfg (`disabled`), que sí
# sobrevive a cualquier recarga. No se recarga aquí: el socket ya surte efecto al
# instante y el fichero solo tiene que estar listo para la próxima recarga ajena.
HAPROXY_CFG=${HAPROXY_CFG:-/etc/haproxy/haproxy.cfg}

# cfg_rc25_a si|no — pone o quita `disabled` en las líneas `server rc25_a` de los
# backends de RadioClub25, sin tocar nada más del fichero.
cfg_rc25_a() {
  local quiero="$1" salida
  salida="$(RC_BACKENDS="$BACKENDS" RC_QUIERO="$quiero" python3 - "$HAPROXY_CFG" <<'PYCFG'
import os, re, sys
ruta = sys.argv[1]; cfg = open(ruta).read()
quiero = os.environ["RC_QUIERO"] == "si"
cambiado = False
for backend in os.environ["RC_BACKENDS"].split():
    # radioclub25_nodes es `backend`, pero icecast y rtmp son bloques `listen`.
    patron = re.compile(r"^(?:backend|listen) %s\n(?:(?!^(?:backend|frontend|userlist|listen) ).*\n)*" % re.escape(backend), re.M)
    bloques = patron.findall(cfg)
    if len(bloques) != 1:
        sys.exit("esperaba 1 bloque %s, hay %d" % (backend, len(bloques)))
    viejo = bloques[0]
    lineas = []
    for l in viejo.splitlines(True):
        if re.match(r"\s*server\s+rc25_a\s", l):
            base = re.sub(r"\s+disabled(?=\s|$)", "", l.rstrip("\n"))
            l = base + (" disabled" if quiero else "") + "\n"
        lineas.append(l)
    nuevo = "".join(lineas)
    if nuevo != viejo:
        cfg = cfg.replace(viejo, nuevo, 1); cambiado = True
if not cambiado:
    print("SIN_CAMBIOS"); sys.exit(0)
open(ruta + ".rc25-tmp", "w").write(cfg)
print("CAMBIADO")
PYCFG
)" || { log "cfg: ERROR preparando haproxy.cfg: $salida"; return 1; }
  [ "$salida" = SIN_CAMBIOS ] && return 0
  if ! haproxy -c -f "$HAPROXY_CFG.rc25-tmp" >/dev/null 2>&1; then
    log "cfg: el haproxy.cfg generado no valida; se deja el actual"; rm -f "$HAPROXY_CFG.rc25-tmp"; return 1
  fi
  cp -p "$HAPROXY_CFG" "$HAPROXY_CFG.bak-rc25-$(date +%Y%m%d_%H%M%S)"
  cat "$HAPROXY_CFG.rc25-tmp" > "$HAPROXY_CFG" && rm -f "$HAPROXY_CFG.rc25-tmp"
  ls -1t "$HAPROXY_CFG".bak-rc25-* 2>/dev/null | tail -n +11 | xargs -r rm -f
  log "cfg: rc25_a $([ "$quiero" = si ] && echo disabled || echo habilitado) en haproxy.cfg (sobrevive a recargas)"
}

bloquear_a() {
  local b
  for b in $BACKENDS; do
    [ "$(estado_srv "$b" rc25_a)" = MAINT ] || { hap "disable server $b/rc25_a" >/dev/null; log "HAProxy: $b/rc25_a → MAINT"; }
  done
  cfg_rc25_a si
}
desbloquear_a() {
  local b
  cfg_rc25_a no
  for b in $BACKENDS; do hap "enable server $b/rc25_a" >/dev/null; done
  log "HAProxy: rc25_a habilitado en $BACKENDS"
}

# srt_a LETRA — mueve el DNAT UDP 8890 (y su MASQUERADE/FORWARD) al nodo.
srt_a() {
  local n="$1" ip port wan t c linea
  ip="$(ip_de "$n")"; port="$(srt_de "$n")"
  wan="$(iptables -t nat -S PREROUTING | awk '/radioclub25/ && /--dport 8890/ {for(i=1;i<=NF;i++) if($i=="-i") {print $(i+1); exit}}')"
  [ -n "$wan" ] || { log "SRT: no hay regla DNAT radioclub25, no se toca"; return 0; }
  for t in nat:PREROUTING nat:POSTROUTING filter:FORWARD; do
    iptables -t "${t%%:*}" -S "${t#*:}" | grep -- '--comment radioclub25' | grep -- '-p udp' | while read -r linea; do
      read -ra c <<< "${linea/#-A /-D }"; iptables -t "${t%%:*}" "${c[@]}"
    done
  done
  iptables -t nat -I PREROUTING -i "$wan" -p udp --dport 8890 -m comment --comment radioclub25 -j DNAT --to-destination "$ip:$port"
  iptables -t nat -I POSTROUTING -o wg0 -p udp -d "$ip" --dport "$port" -m comment --comment radioclub25 -j MASQUERADE
  iptables -I FORWARD -i "$wan" -o wg0 -p udp -d "$ip" --dport "$port" -m comment --comment radioclub25 -j ACCEPT
  iptables -I FORWARD -i wg0 -o "$wan" -p udp -s "$ip" --sport "$port" -m conntrack --ctstate RELATED,ESTABLISHED -m comment --comment radioclub25 -j ACCEPT
  netfilter-persistent save >/dev/null 2>&1 || true
  log "SRT: 8890/udp → $ip:$port"
}

marcar_principal() { mkdir -p "$ESTADO_DIR"; echo "$1" > "$PRINCIPAL_F"; }

promover_alguno() {
  local n repo i copia
  bloquear_a   # antes de arrancar nada: si A revive a medio camino, no recibe tráfico
  for n in $CANDIDATOS; do
    repo="$(repo_de "$n")"
    copia="$(nodo "$n" "test -f $repo/data/radioclub25.db && cat $repo/data/.ha-sync 2>/dev/null || echo SIN-DATOS" 2>/dev/null)" \
      || { log "${n^^}: sin acceso SSH, se salta"; continue; }
    [ "$copia" = SIN-DATOS ] && { log "${n^^}: sin data/radioclub25.db, se salta"; continue; }
    log "${n^^}: promoviendo (última copia de A: ${copia:-desconocida})"
    nodo "$n" "cd $repo && CONFIRMAR=si timeout 240 scripts/ha/promover.sh" 2>&1 | sed "s/^/    [${n^^}] /"
    for i in $(seq 12); do
      [ "$(estado_srv radioclub25_nodes "rc25_$n")" = UP ] && break
      sleep 5
    done
    if [ "$(estado_srv radioclub25_nodes "rc25_$n")" = UP ]; then
      marcar_principal "$n"
      srt_a "$n"
      avisar "A cayó; ${n^^} promovido automáticamente (copia de A: ${copia:-desconocida}). Failback manual: scripts/ha/README.md"
      return 0
    fi
    log "${n^^}: HAProxy no lo ve UP tras promover; se detiene su stack"
    nodo "$n" "cd $repo && docker compose stop && rm -f data/.ha-principal" 2>&1 | sed "s/^/    [${n^^}] /"
  done
  desbloquear_a   # nadie pudo: que A retome en cuanto vuelva (su base es la buena)
  avisar "A cayó y ninguna reserva ($CANDIDATOS) pudo promoverse; se reintenta en ${GRACIA_SEG}s"
  return 1
}

vigilar() {
  local caida_desde=0 ultimo_aviso=0 ahora activo p
  mkdir -p "$ESTADO_DIR"
  log "vigilando RadioClub25 (gracia ${GRACIA_SEG}s, candidatos: $CANDIDATOS)"
  while true; do
    ahora=$(date +%s)
    activo="$(servido_por)"
    if [ -f "$PRINCIPAL_F" ]; then
      p="$(cat "$PRINCIPAL_F")"
      bloquear_a
      if [ "$activo" != "$p" ] && [ $((ahora - ultimo_aviso)) -ge 600 ]; then
        avisar "la promovida (${p^^}) no está sirviendo (ahora: ${activo:-nadie}); no se promueve otra sola"
        ultimo_aviso=$ahora
      fi
    elif [ -n "$activo" ] && [ "$activo" != a ]; then
      log "${activo^^} sirve sin A: promoción manual detectada, se adopta"
      marcar_principal "$activo"; bloquear_a; srt_a "$activo"
      caida_desde=0
    elif [ "$activo" = a ] || edge_ok a; then
      [ "$caida_desde" -ne 0 ] && log "A vuelve a responder"
      caida_desde=0
    elif [ -f "$PAUSA_F" ]; then
      [ "$caida_desde" -eq 0 ] && log "nadie sirve, pero hay pausa ($PAUSA_F): no se promueve"
      caida_desde=$ahora
    elif [ "$caida_desde" -eq 0 ]; then
      caida_desde=$ahora
      log "nadie sirve RadioClub25; se promueve en ${GRACIA_SEG}s si A no vuelve"
    elif [ $((ahora - caida_desde)) -ge "$GRACIA_SEG" ]; then
      promover_alguno && caida_desde=0 || caida_desde=$(date +%s)
    fi
    sleep "$INTERVALO"
  done
}

estado() {
  local n b
  echo "principal: $( [ -f "$PRINCIPAL_F" ] && echo "$(cat "$PRINCIPAL_F" | tr a-z A-Z) (promovida)" || echo "A")"
  [ -f "$PAUSA_F" ] && echo "PAUSA activa: no promueve"
  for b in $BACKENDS; do
    printf '%-20s' "$b"; for n in a b c; do printf ' rc25_%s=%-5s' "$n" "$(estado_srv "$b" "rc25_$n")"; done; echo
  done
  iptables -t nat -S PREROUTING | grep radioclub25 | sed 's/^/SRT: /'
}

failback_listo() {
  [ -f "$PRINCIPAL_F" ] || { echo "A ya es la principal: nada que hacer"; exit 0; }
  local p; p="$(cat "$PRINCIPAL_F")"
  if edge_ok "$p" && [ "${FORZAR:-}" != si ]; then
    echo "${p^^} sigue sirviendo. Termine el failback (README) y detenga su stack, o FORZAR=si."; exit 1
  fi
  edge_ok a || { echo "A no responde en :$EDGE_PORT/healthz: arránquela antes."; exit 1; }
  rm -f "$PRINCIPAL_F"
  desbloquear_a
  srt_a a
  avisar "failback hecho: A vuelve a ser la principal"
}

case "${1:-vigilar}" in
  vigilar)        vigilar ;;
  estado)         estado ;;
  failback-listo) failback_listo ;;
  *) echo "uso: $0 [vigilar|estado|failback-listo]"; exit 2 ;;
esac
