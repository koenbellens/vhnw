#!/bin/bash
# VHNW Mining-OS - bouwconfiguratie (Debian bookworm live-build, UEFI + BIOS).
# Draait in de LXD-container "vhnw-build" op welkomhome. Gedeelde map: /srv/vhnw
#
#   /srv/vhnw/assets         de bestanden uit os-build/assets (scripts, units, menu, logo)
#   /srv/vhnw/out            vhnw-agent (Go) + xmrig binaries
#   /srv/vhnw/secrets        hub-token (alleen lezen door root, nooit in de repo)
#   /srv/vhnw/os-build       het resultaat van dit script (live-build werkmap)
set -euo pipefail

SRC=/srv/vhnw
B=$SRC/os-build
INC=$B/config/includes.chroot

[ -s "$SRC/secrets/hub-token" ] || { echo "hub-token ontbreekt"; exit 1; }
[ -x "$SRC/out/vhnw-agent" ] || { echo "vhnw-agent ontbreekt"; exit 1; }
[ -x "$SRC/out/xmrig" ] || { echo "xmrig ontbreekt"; exit 1; }

rm -rf "$B"
mkdir -p "$B"
cd "$B"

lb config noauto \
	--distribution bookworm \
	--archive-areas "main contrib non-free non-free-firmware" \
	--bootloaders "grub-efi,syslinux" \
	--binary-images iso-hybrid \
	--debian-installer none \
	--iso-volume "VHNW-MINER" \
	--iso-application "VHNW Mining-OS" \
	--iso-publisher "VBNW" \
	--linux-flavours amd64 \
	--apt-recommends false \
	--backports true \
	--security true \
	--updates true \
	--memtest none \
	--firmware-chroot false \
	--firmware-binary false \
	--bootappend-live "boot=live components username=vhnw hostname=vhnw-miner timezone=Europe/Amsterdam locales=nl_NL.UTF-8 quiet"

# ---- pakketten (netjes en kort; build 9 had veel firmware die een N100 niet nodig heeft) ----
mkdir -p config/package-lists
cat > config/package-lists/vhnw.list.chroot <<'EOF'
live-boot
live-config
live-config-systemd
linux-image-amd64
systemd-resolved
sudo
openssh-server
network-manager
wpasupplicant
wireless-regdb
iw
rfkill
curl
ca-certificates
rsync
htop
usbutils
locales
fonts-dejavu-core
xserver-xorg-core
xserver-xorg-input-all
xserver-xorg-video-all
xserver-xorg-legacy
xinit
x11-xserver-utils
dbus-x11
openbox
unclutter
wmctrl
xdotool
chromium
chromium-l10n
grub-common
grub-efi-amd64
grub-pc-bin
efibootmgr
parted
gdisk
dosfstools
firmware-iwlwifi
firmware-realtek
firmware-atheros
firmware-brcm80211
firmware-misc-nonfree
firmware-amd-graphics
firmware-intel-graphics
firmware-intel-misc
firmware-intel-sound
firmware-sof-signed
firmware-libertas
firmware-ti-connectivity
EOF

# ---- kernel/firmware uit bookworm-backports (nodig voor de WiFi van de N100) ----
mkdir -p config/archives
cat > config/archives/vhnw-backports.pref.chroot <<'EOF'
Package: linux-image-* linux-image-amd64 firmware-iwlwifi firmware-realtek firmware-atheros firmware-brcm80211 firmware-misc-nonfree firmware-amd-graphics firmware-intel-graphics firmware-intel-misc firmware-intel-sound firmware-sof-signed firmware-libertas firmware-ti-connectivity wireless-regdb
Pin: release n=bookworm-backports
Pin-Priority: 600
EOF

# ---- bestanden in het systeem ----
mkdir -p "$INC/usr/local/bin" "$INC/etc/vhnw" "$INC/etc/systemd/system" "$INC/etc/ssh/sshd_config.d" "$INC/etc/sudoers.d" "$INC/home/vhnw"
install -m 755 "$SRC/out/vhnw-agent" "$INC/usr/local/bin/vhnw-agent"
install -m 755 "$SRC/out/xmrig" "$INC/usr/local/bin/xmrig"
for f in wifi batterij; do install -m 755 "$SRC/assets/$f" "$INC/usr/local/bin/$f"; done
# het installatiescript onderhouden we zelf (build/files/vhnw-install), niet meer de gered kopie
install -m 755 "$SRC/assets/vhnw-install" "$INC/usr/local/bin/vhnw-install"

# services en autologin (tty1 = kiosk, tty2 = WiFi/hulp-console)
install -m 644 "$SRC/assets/vhnw-agent.service" "$INC/etc/systemd/system/vhnw-agent.service"
for d in getty@tty1.service.d getty@tty2.service.d autovt@tty2.service.d; do
	mkdir -p "$INC/etc/systemd/system/$d"
	install -m 644 "$SRC/assets/$d/autologin.conf" "$INC/etc/systemd/system/$d/autologin.conf"
done

# kiosk-start
install -m 644 "$SRC/assets/bash_profile" "$INC/home/vhnw/.bash_profile"
install -m 755 "$SRC/assets/xinitrc" "$INC/home/vhnw/.xinitrc"
# openbox: onderaan ruimte voor de taakbalk, app-vensters boven het bureaublad (gemaakt met make-rc.py)
mkdir -p "$INC/home/vhnw/.config/openbox"
install -m 644 "$SRC/assets/rc.xml" "$INC/home/vhnw/.config/openbox/rc.xml"

# SSH: alleen sleutel, geen root-login. Build 9 had een vast wachtwoord: dat komt er NIET meer in.
cat > "$INC/etc/ssh/sshd_config.d/vhnw.conf" <<'EOF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
EOF
mkdir -p "$INC/home/vhnw/.ssh"
cp "$SRC/ssh/authorized_keys" "$INC/home/vhnw/.ssh/authorized_keys"
chmod 700 "$INC/home/vhnw/.ssh"
chmod 600 "$INC/home/vhnw/.ssh/authorized_keys"

# sudo: alleen wat het kiosk-systeem echt nodig heeft (build 9: NOPASSWD voor alles)
cat > "$INC/etc/sudoers.d/vhnw" <<'EOF'
vhnw ALL=(root) NOPASSWD: /usr/bin/nmcli, /usr/local/bin/vhnw-install, /usr/bin/systemctl, /usr/sbin/poweroff, /usr/sbin/reboot
EOF
chmod 440 "$INC/etc/sudoers.d/vhnw"

# agent-config met het hub-token (token staat alleen in de ISO, niet in de repo)
TOKEN=$(cat "$SRC/secrets/hub-token")
cat > "$INC/etc/vhnw/config.json" <<EOF
{
  "web_host": "0.0.0.0",
  "web_port": 8420,
  "miner_path": "/usr/local/bin/xmrig",
  "algo": "rx",
  "pool": "hash.vbnw.nl:3333",
  "tls": false,
  "wallet": "431o1Hr1AKCGBafx3AL4xwGeuB5XntzQE2DkPSYGTzaNb7pcvUSVUhtSSZ9vuNorPMSGWW4jSRUbqhr55iNfoqr26RJZtgv",
  "worker": "vhnw-miner",
  "referral": "",
  "password": "x",
  "miner_api_host": "127.0.0.1",
  "miner_api_port": 18000,
  "extra_args": [],
  "auto_start": true,
  "restart_delay_seconds": 5,
  "health_grace_seconds": 90,
  "threads": 0,
  "community": {
    "enabled": true,
    "hub_url": "https://hash.vbnw.nl",
    "owner": "Koen",
    "device_name": "vhnw-miner",
    "device_type": "cpu-agent",
    "token": "$TOKEN",
    "interval_seconds": 15
  }
}
EOF
chmod 600 "$INC/etc/vhnw/config.json"

# ---- hook: gebruiker, services ----
mkdir -p config/hooks/live
cat > config/hooks/live/0100-vhnw.hook.chroot <<'EOF'
#!/bin/sh
set -e
id vhnw >/dev/null 2>&1 || useradd -m -u 1000 -s /bin/bash -G sudo,audio,video,plugdev,netdev vhnw
passwd -l vhnw || true
passwd -l root || true
chown -R vhnw:vhnw /home/vhnw
chmod 700 /home/vhnw/.ssh
chmod 600 /home/vhnw/.ssh/authorized_keys
chmod 600 /etc/vhnw/config.json
systemctl enable vhnw-agent.service NetworkManager.service ssh.service
# vangnet: zonder Intel-GPU-firmware (i915) blijft het scherm zwart op de N100. Dan de bouw laten falen.
for f in /lib/firmware/i915/tgl_guc_70.bin /lib/firmware/i915/adlp_guc_70.bin; do
	[ -e "$f" ] || { echo "ONTBREEKT: $f (firmware-intel-graphics?)"; exit 1; }
done
# nl_NL.UTF-8 beschikbaar maken
sed -i 's/^# *nl_NL.UTF-8/nl_NL.UTF-8/' /etc/locale.gen || true
locale-gen || true
EOF
chmod 755 config/hooks/live/0100-vhnw.hook.chroot

# ---- opstartmenu in VHNW-stijl (UEFI/GRUB en BIOS/syslinux) ----
A=$SRC/assets
mkdir -p config/bootloaders
cp -r /usr/share/live/build/bootloaders/. config/bootloaders/
BL=config/bootloaders
python3 - <<'PY'
import base64
b64 = base64.b64encode(open('/srv/vhnw/assets/logo-boot.png', 'rb').read()).decode()
t = open('/srv/vhnw/assets/splash.svg.in', encoding='utf-8').read().replace('@LOGO_B64@', b64)
open('config/bootloaders/syslinux_common/splash.svg', 'w', encoding='utf-8').write(t)
PY
cp "$A/live.cfg.in" "$BL/syslinux_common/live.cfg.in"
cp "$A/grub.cfg" "$BL/grub-pc/grub.cfg"
sed -i 's/^set default=0/set default=0\nset timeout=5/' "$BL/grub-pc/config.cfg"
sed -i 's/Live Boot Menu with GRUB/VHNW Mining-OS/' "$BL/grub-pc/live-theme/theme.txt"
sed -i 's/@KEYMAP_SHORT@/Enter = starten  ·  e = opties  ·  c = opdrachtregel/' "$BL/grub-pc/live-theme/theme.txt"
sed -i 's/@TIMEOUT_NOTIFICATION_LONG@/Automatisch starten over %d s. Druk op een toets om te kiezen./' "$BL/grub-pc/live-theme/theme.txt"
sed -i 's/^menu title Boot menu/menu title VHNW Mining-OS/' "$BL/syslinux_common/menu.cfg"
sed -i 's/^timeout 0/timeout 50/' "$BL/isolinux/isolinux.cfg"
sed -i 's/^menu tabmsg .*/menu tabmsg Enter = starten, Tab = opties/' "$BL/syslinux_common/stdmenu.cfg"

echo "configuratie klaar in $B"
