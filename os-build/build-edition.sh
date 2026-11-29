#!/bin/bash
# Bouwt een uitvoering van het VHNW-systeem (draait in de container vhnw-build op welkomhome).
#   bash /srv/vhnw/build-edition.sh miner   [label]    -> /srv/vhnw/out/vhnw-miner-<label>.iso
#   bash /srv/vhnw/build-edition.sh desktop [label]    -> /srv/vhnw/out/vhnw-desktop-<label>.iso
# Het label is vrij (bijv. v9a); zonder label wordt de datum gebruikt. De logs staan in /srv/vhnw/build-<edition>-<label>.log
set -euo pipefail

ED=${1:-}
case "$ED" in miner | desktop) ;; *) echo "gebruik: $0 miner|desktop [label]"; exit 2 ;; esac
LABEL=${2:-$(date +%Y%m%d)}
SRC=/srv/vhnw
LOG=$SRC/build-$ED-$LABEL.log
OUT=$SRC/out/vhnw-$ED-$LABEL.iso

echo "bouwen: $ED ($LABEL), log: $LOG"
cd "$SRC"
EDITION=$ED bash prepare.sh >"$LOG" 2>&1
cd "$SRC/os-build"
lb build >>"$LOG" 2>&1
cp live-image-amd64.hybrid.iso "$OUT"
sha256sum "$OUT" | tee -a "$LOG"
echo "klaar: $OUT"
