#!/usr/bin/env bash
#
# instalar-auto-promover.sh — instala/actualiza el vigilante rc25-auto-promover en el VPS.
# Se ejecuta desde cualquier nodo con SSH al VPS (repetible):
#
#   scripts/ha/instalar-auto-promover.sh
#   VPS_KEY=~/.ssh/vps_restaurante scripts/ha/instalar-auto-promover.sh   # desde A
#
# Copia auto-promover.sh a /usr/local/sbin/rc25-auto-promover, crea el servicio
# systemd y lo (re)arranca. No pisa /etc/default/rc25-auto-promover si ya existe.
set -euo pipefail
cd "$(dirname "$0")"

VPS="${VPS:-ubuntu@10.10.0.1}"
VPS_KEY="${VPS_KEY:-$HOME/.ssh/id_ed25519}"
SSH=(ssh -i "$VPS_KEY" -o BatchMode=yes -o ConnectTimeout=10 "$VPS")

bash -n auto-promover.sh
scp -q -i "$VPS_KEY" -o BatchMode=yes auto-promover.sh "$VPS:/tmp/rc25-auto-promover"

"${SSH[@]}" 'sudo bash -s' <<'EOF'
set -euo pipefail
install -m 755 -o root -g root /tmp/rc25-auto-promover /usr/local/sbin/rc25-auto-promover
rm -f /tmp/rc25-auto-promover

[ -f /etc/default/rc25-auto-promover ] || cat > /etc/default/rc25-auto-promover <<'CONF'
# Vigilante de RadioClub25 (scripts/ha/auto-promover.sh). Tras cambiar:
#   sudo systemctl restart rc25-auto-promover
# GRACIA_SEG=120        # segundos sin nadie sirviendo antes de promover
# CANDIDATOS="c b"      # orden de las reservas
# NOTIFICAR="/ruta/a/script"   # recibe el mensaje como $1 (Telegram, etc.)
CONF

cat > /etc/systemd/system/rc25-auto-promover.service <<'UNIT'
[Unit]
Description=RadioClub25: promueve una reserva si el nodo A cae
After=network-online.target haproxy.service wg-quick@wg0.service
Wants=network-online.target

[Service]
ExecStart=/usr/local/sbin/rc25-auto-promover vigilar
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
systemctl enable --now rc25-auto-promover >/dev/null 2>&1
systemctl restart rc25-auto-promover
sleep 3
systemctl is-active rc25-auto-promover
journalctl -u rc25-auto-promover -n 15 --no-pager -o cat
EOF
