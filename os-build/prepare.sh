#!/bin/bash
# VHNW Mining-OS - bouwconfiguratie (Debian bookworm live-build, UEFI + BIOS).
# Draait in de LXD-container "vhnw-build" op welkomhome. Gedeelde map: /srv/vhnw
#
#   /srv/vhnw/assets         de bestanden uit os-build/assets (scripts, units, menu, logo)
#   /srv/vhnw/out            vhnw-agent (Go) + xmrig binaries
#   /srv/vhnw/secrets        hub-token (alleen lezen door root, nooit in de repo)
#   /srv/vhnw/os-build       het resultaat van dit script (live-build werkmap)
set -euo pipefail

# Uitvoering: EDITION=miner (standaard) of EDITION=desktop. Dezelfde basis; alleen naam, hostnaam, beginstand
# van het mijnen en (later) de extra programma's verschillen. Gebruik: EDITION=desktop bash prepare.sh
EDITION=${EDITION:-miner}
case "$EDITION" in
miner)   ED_NAME="VHNW Mining-OS"; ED_VOL="VHNW-MINER";   ED_HOST="vhnw-miner";   ED_AUTOSTART=true;  ED_COMMUNITY=true ;;
desktop) ED_NAME="VBNW Desktop";   ED_VOL="VBNW-DESKTOP"; ED_HOST="vhnw-desktop"; ED_AUTOSTART=false; ED_COMMUNITY=false ;;
*) echo "EDITION moet 'miner' of 'desktop' zijn (kreeg '$EDITION')"; exit 1 ;;
esac
echo "== uitvoering: $EDITION ($ED_NAME) =="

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
	--iso-volume "$ED_VOL" \
	--iso-application "$ED_NAME" \
	--iso-publisher "VBNW" \
	--linux-flavours amd64 \
	--apt-recommends false \
	--backports true \
	--security true \
	--updates true \
	--apt-source-archives false \
	--mirror-binary "https://deb.debian.org/debian/" \
	--mirror-binary-security "https://security.debian.org/debian-security/" \
	--parent-mirror-binary "https://deb.debian.org/debian/" \
	--parent-mirror-binary-security "https://security.debian.org/debian-security/" \
	--memtest none \
	--firmware-chroot false \
	--firmware-binary false \
	--bootappend-live "boot=live components username=vhnw hostname=$ED_HOST timezone=Europe/Amsterdam locales=nl_NL.UTF-8 quiet"

# ---- pakketten (netjes en kort; build 9 had veel firmware die een N100 niet nodig heeft) ----
mkdir -p config/package-lists
cat > config/package-lists/vhnw.list.chroot <<'EOF'
live-boot
live-config
live-config-systemd
unattended-upgrades
linux-image-amd64
systemd-resolved
sudo
openssh-server
network-manager
modemmanager
libmbim-utils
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
libpam-systemd
dbus-user-session
pipewire
pipewire-pulse
pipewire-alsa
wireplumber
libspa-0.2-modules
pulseaudio-utils
alsa-utils
libgl1-mesa-dri
mesa-va-drivers
intel-media-va-driver
i965-va-driver
libva2
libva-drm2
libva-x11-2
vainfo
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
# kopie van de assets met de naam en hostnaam van deze uitvoering (de bronbestanden blijven op "VHNW Mining-OS"/"vhnw-miner" staan)
ASSETS=$B/assets-ed
mkdir -p "$ASSETS"
cp -r "$SRC/assets/." "$ASSETS/"
sed -i "s/VHNW Mining-OS/$ED_NAME/g; s/hostname=vhnw-miner/hostname=$ED_HOST/g" "$ASSETS/grub.cfg" "$ASSETS/live.cfg.in" "$ASSETS/splash.svg.in"
sed -i "s/VHNW Mining-OS/$ED_NAME/g; s/^HOSTNAME_NEW=\"vhnw-miner\"/HOSTNAME_NEW=\"$ED_HOST\"/" "$ASSETS/vhnw-install"
# vangnet: de vervanging moet echt gelukt zijn
grep -q "hostname=$ED_HOST" "$ASSETS/grub.cfg" && grep -q "^HOSTNAME_NEW=\"$ED_HOST\"" "$ASSETS/vhnw-install" && grep -q "$ED_NAME" "$ASSETS/live.cfg.in" \
	|| { echo "FOUT: naam/hostnaam voor '$EDITION' niet overal ingevuld"; exit 1; }
echo "$EDITION" > "$INC/etc/vhnw/edition"

install -m 755 "$SRC/out/vhnw-agent" "$INC/usr/local/bin/vhnw-agent"
install -m 755 "$SRC/out/xmrig" "$INC/usr/local/bin/xmrig"
for f in wifi batterij vhnw-key vhnw-greeter-screen; do install -m 755 "$SRC/assets/$f" "$INC/usr/local/bin/$f"; done
# het installatiescript onderhouden we zelf (build/files/vhnw-install), niet meer de gered kopie
install -m 755 "$ASSETS/vhnw-install" "$INC/usr/local/bin/vhnw-install"

# services en autologin (tty1 = kiosk, tty2 = WiFi/hulp-console)
install -m 644 "$SRC/assets/vhnw-agent.service" "$INC/etc/systemd/system/vhnw-agent.service"
GETTY_DROPINS="getty@tty1.service.d getty@tty2.service.d autovt@tty2.service.d"
# Desktop: tty1 logt niet vanzelf in; het inlogscherm (lightdm) neemt het scherm. tty2 blijft de hulpconsole.
[ "$EDITION" = desktop ] && GETTY_DROPINS="getty@tty2.service.d autovt@tty2.service.d"
for d in $GETTY_DROPINS; do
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
if [ "$EDITION" = desktop ]; then
	# Desktop heeft een echt wachtwoord. "sudo systemctl" zonder wachtwoord is gelijk aan root (je kunt er elk programma als root mee laten draaien):
	# dat verdwijnt hier. De agent draait zelf als root en heeft het niet nodig. Voor al het andere vraagt sudo het wachtwoord.
	sed -i 's# /usr/bin/systemctl,##' "$INC/etc/sudoers.d/vhnw"
	grep -q systemctl "$INC/etc/sudoers.d/vhnw" && { echo "FOUT: systemctl staat nog in sudoers"; exit 1; }
fi
chmod 440 "$INC/etc/sudoers.d/vhnw"

# ---- Desktop: inlogscherm (lightdm) en vergrendelen ----
# Op de live-USB logt lightdm vanzelf in als "vhnw" (om uit te proberen); vhnw-install haalt dat weg en zet het wachtwoord,
# zodat de geïnstalleerde machine bij het opstarten om het wachtwoord vraagt. Het scherm vergrendelt na 10 minuten (xinitrc).
if [ "$EDITION" = desktop ]; then
	cat >> config/package-lists/vhnw-desktop.list.chroot <<'EOF'
lightdm
lightdm-gtk-greeter
xss-lock
adwaita-icon-theme
pcmanfm
gvfs
gvfs-backends
udisks2
policykit-1
shared-mime-info
librsvg2-common
file
gnome-themes-extra
x11-utils
libreoffice-writer
libreoffice-calc
libreoffice-gtk3
libreoffice-l10n-nl
libreoffice-style-colibre
hunspell-nl
fonts-liberation2
fonts-crosextra-carlito
fonts-crosextra-caladea
EOF
	mkdir -p "$INC/etc/lightdm/lightdm.conf.d" "$INC/usr/share/xsessions"
	cat > "$INC/etc/lightdm/lightdm.conf.d/50-vhnw.conf" <<'EOF'
[Seat:*]
user-session=vhnw
greeter-session=lightdm-gtk-greeter
allow-guest=false
greeter-hide-users=false
display-setup-script=/usr/local/bin/vhnw-greeter-screen
EOF
	cat > "$INC/etc/lightdm/lightdm.conf.d/50-vhnw-live.conf" <<'EOF'
[Seat:*]
autologin-user=vhnw
autologin-user-timeout=0
autologin-session=vhnw
EOF
	cat > "$INC/usr/share/xsessions/vhnw.desktop" <<'EOF'
[Desktop Entry]
Name=VBNW Desktop
Comment=VBNW Desktop
Exec=/home/vhnw/.xinitrc
Type=Application
EOF
	cat > "$INC/etc/lightdm/lightdm-gtk-greeter.conf" <<'EOF'
[greeter]
background=#0b1020
font-name=DejaVu Sans 12
clock-format=%H:%M
indicators=~host;~spacer;~clock;~spacer;~power
EOF

	# ---- Desktop: bestanden en foto's ----
	# De bestandsbeheerder (pcmanfm) start via Start > Bestanden. Afbeeldingen, pdf, video, audio en tekst opent hij in de browser
	# (een app-venster van het bureaublad, dus ook in de taakbalk). USB-sticks horen via udisks2/gvfs vanzelf in de zijbalk.
	mkdir -p "$INC/usr/share/applications" "$INC/etc/xdg/pcmanfm/default" "$INC/home/vhnw/Downloads" "$INC/home/vhnw/Documenten" "$INC/home/vhnw/Afbeeldingen"
	cat > "$INC/usr/local/bin/vhnw-open" <<'EOF'
#!/bin/sh
# Opent een bestand (afbeelding, pdf, video, audio, tekst) in de browser als app-venster van het bureaublad.
# Zelfde profielmap als de apps (dan opent het in de draaiende browser) en klasse vhnw-app (dan staat het in de taakbalk).
exec chromium --class=vhnw-app --user-data-dir="$HOME/.config/vhnw-apps" --no-first-run --noerrdialogs \
	--password-store=basic --lang=nl --disable-sync --no-default-browser-check "$@"
EOF
	chmod 755 "$INC/usr/local/bin/vhnw-open"
	cat > "$INC/usr/share/applications/vhnw-open.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=VBNW Viewer
Comment=Opent afbeeldingen, pdf, video, audio en tekst in de browser
Exec=/usr/local/bin/vhnw-open %U
Terminal=false
NoDisplay=true
MimeType=image/png;image/jpeg;image/gif;image/webp;image/bmp;image/svg+xml;application/pdf;text/plain;video/mp4;video/webm;video/x-matroska;audio/mpeg;audio/ogg;audio/flac;audio/mp4;
EOF
	# Bewust geen text/html: een zelf gedownload html-bestand moet niet in het profiel van de apps (met ingelogde sessies) opengaan.
	cat > "$INC/etc/xdg/mimeapps.list" <<'EOF'
[Default Applications]
image/png=vhnw-open.desktop
image/jpeg=vhnw-open.desktop
image/gif=vhnw-open.desktop
image/webp=vhnw-open.desktop
image/bmp=vhnw-open.desktop
image/svg+xml=vhnw-open.desktop
application/pdf=vhnw-open.desktop
text/plain=vhnw-open.desktop
video/mp4=vhnw-open.desktop
video/webm=vhnw-open.desktop
video/x-matroska=vhnw-open.desktop
audio/mpeg=vhnw-open.desktop
audio/ogg=vhnw-open.desktop
audio/flac=vhnw-open.desktop
audio/mp4=vhnw-open.desktop
application/vnd.oasis.opendocument.text=libreoffice-writer.desktop
application/vnd.openxmlformats-officedocument.wordprocessingml.document=libreoffice-writer.desktop
application/msword=libreoffice-writer.desktop
application/rtf=libreoffice-writer.desktop
text/rtf=libreoffice-writer.desktop
application/vnd.oasis.opendocument.spreadsheet=libreoffice-calc.desktop
application/vnd.openxmlformats-officedocument.spreadsheetml.sheet=libreoffice-calc.desktop
application/vnd.ms-excel=libreoffice-calc.desktop
text/csv=libreoffice-calc.desktop
EOF
	# pcmanfm is een GTK2-programma; GTK_THEME werkt daar niet. Het donkere Adwaita-thema (gnome-themes-extra) past bij het bureaublad.
	mkdir -p "$INC/etc/gtk-2.0"
	cat > "$INC/etc/gtk-2.0/gtkrc" <<'EOF'
gtk-theme-name = "Adwaita-dark"
gtk-icon-theme-name = "Adwaita"
gtk-font-name = "DejaVu Sans 10"
EOF
	# autorun=0: een USB-stick met een programma erop start nooit vanzelf
	cat > "$INC/etc/xdg/pcmanfm/default/pcmanfm.conf" <<'EOF'
[config]
bm_open_method=0

[volume]
mount_on_startup=0
mount_removable=1
autorun=0

[ui]
always_show_tabs=0
show_statusbar=1
side_pane_mode=places
EOF
fi

# Geluid op de Samsung Galaxy Chromebook Go (SOF jsl_da7219): Debian heeft geen UCM-profiel voor die kaart.
# De regel raakt alleen die ene kaart, dus andere apparaten merken er niets van.
mkdir -p "$INC/etc/wireplumber/main.lua.d"
cp "$SRC/assets/51-vhnw-chromebook.lua" "$INC/etc/wireplumber/main.lua.d/51-vhnw-chromebook.lua"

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
  "worker": "$ED_HOST",
  "referral": "",
  "password": "x",
  "miner_api_host": "127.0.0.1",
  "miner_api_port": 18000,
  "extra_args": [],
  "auto_start": $ED_AUTOSTART,
  "low_ram_guard": true,
  "restart_delay_seconds": 5,
  "health_grace_seconds": 90,
  "threads": 0,
  "community": {
    "enabled": $ED_COMMUNITY,
    "hub_url": "https://hash.vbnw.nl",
    "owner": "Koen",
    "device_name": "$ED_HOST",
    "device_type": "cpu-agent",
    "token": "$TOKEN",
    "interval_seconds": 15
  }
}
EOF
chmod 600 "$INC/etc/vhnw/config.json"

# ---- updates (Debian): zie docs/UPDATE-VOORSTEL.md ----
# De agent (als root) bepaalt zelf wanneer er wordt gecontroleerd en geïnstalleerd, en niets gebeurt op eigen houtje. Voor de stand "Automatisch"
# gebruikt hij unattended-upgrades, beperkt tot beveiligings- en backports-updates (de kernel en firmware die we al uit backports hebben).
# Geen vertalingen ophalen: minder verkeer. De Debian-eigen timers staan uit (zie de hook), anders zou apt ook in de stand "Uit" zelf verbinden.
mkdir -p "$INC/etc/apt/apt.conf.d"
cat > "$INC/etc/apt/apt.conf.d/52vhnw-updates" <<'EOF'
Acquire::Languages "none";
APT::Periodic::Update-Package-Lists "0";
APT::Periodic::Unattended-Upgrade "0";
// De standaardlijst van het pakket laat ook gewone Debian-updates toe (label=Debian). Die vullen onze lijst aan in plaats van haar te vervangen,
// dus eerst leegmaken: "Automatisch" is alleen beveiliging en backports (getest met unattended-upgrade --dry-run).
#clear Unattended-Upgrade::Origins-Pattern;
Unattended-Upgrade::Origins-Pattern {
	"origin=Debian,codename=${distro_codename}-security,label=Debian-Security";
	"origin=Debian,codename=${distro_codename},label=Debian-Security";
	"origin=Debian Backports,codename=${distro_codename}-backports,label=Debian Backports";
};
Unattended-Upgrade::Remove-Unused-Kernel-Packages "false";
Unattended-Upgrade::Remove-Unused-Dependencies "false";
Unattended-Upgrade::Automatic-Reboot "false";
Unattended-Upgrade::MinimalSteps "true";
Unattended-Upgrade::Mail "";
EOF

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
# Desktop: inlogscherm aan en grafisch opstarten (vangnet: zonder lightdm laat de bouw falen)
if [ "$(cat /etc/vhnw/edition 2>/dev/null)" = desktop ]; then
	[ -x /usr/sbin/lightdm ] || { echo "ONTBREEKT: lightdm"; exit 1; }
	[ -e /usr/bin/xss-lock ] || { echo "ONTBREEKT: xss-lock"; exit 1; }
	[ -e /usr/bin/dm-tool ] || { echo "ONTBREEKT: dm-tool"; exit 1; }
	[ -x /usr/bin/pcmanfm ] || { echo "ONTBREEKT: pcmanfm"; exit 1; }
	[ -d /usr/share/themes/Adwaita-dark/gtk-2.0 ] || { echo "ONTBREEKT: GTK2-thema Adwaita-dark (gnome-themes-extra)"; exit 1; }
	[ -x /usr/bin/file ] || { echo "ONTBREEKT: file (voor xdg-open)"; exit 1; }
	[ -x /usr/bin/soffice ] || { echo "ONTBREEKT: soffice (libreoffice)"; exit 1; }
	[ -e /usr/share/applications/libreoffice-writer.desktop ] && [ -e /usr/share/applications/libreoffice-calc.desktop ] || { echo "ONTBREEKT: libreoffice-writer/calc .desktop"; exit 1; }
	ls /usr/lib/libreoffice/program/libvclplug_gtk3lo.so >/dev/null 2>&1 || { echo "ONTBREEKT: libreoffice-gtk3"; exit 1; }
	ls /usr/lib/libreoffice/program/resource/nl >/dev/null 2>&1 || ls /usr/lib/libreoffice/program/resource/nl/* >/dev/null 2>&1 || ls /usr/lib/libreoffice/share/config/*nl* >/dev/null 2>&1 || echo "WAARSCHUWING: Nederlandse taalbestanden van LibreOffice niet gevonden (libreoffice-l10n-nl?)"
	[ -e /usr/bin/udisksctl ] || { echo "ONTBREEKT: udisksctl (udisks2)"; exit 1; }
	ls /usr/libexec/gvfs-udisks2-volume-monitor /usr/lib/gvfs/gvfs-udisks2-volume-monitor 2>/dev/null | grep -q . || { echo "ONTBREEKT: gvfs-udisks2-volume-monitor (gvfs)"; exit 1; }
	[ -e /usr/share/applications/vhnw-open.desktop ] || { echo "ONTBREEKT: vhnw-open.desktop"; exit 1; }
	systemctl enable lightdm.service
	systemctl set-default graphical.target
fi
# updates: de Debian-timers uit (de agent plant zelf), en controleer dat unattended-upgrades er is
systemctl mask apt-daily.timer apt-daily-upgrade.timer apt-daily.service apt-daily-upgrade.service || true
[ -x /usr/bin/unattended-upgrade ] || { echo "ONTBREEKT: unattended-upgrade"; exit 1; }
# geluid: PipeWire draait als gebruikersdienst in de sessie van vhnw (socket-activatie)
systemctl --global enable pipewire.socket pipewire-pulse.socket wireplumber.service || true
# vangnet: zonder deze onderdelen geen geluid of videoversnelling; dan de bouw laten falen
for f in /usr/bin/pipewire /usr/bin/wireplumber /usr/bin/wpctl /usr/bin/pipewire-pulse; do
	[ -e "$f" ] || { echo "ONTBREEKT: $f (pipewire-pakketten?)"; exit 1; }
done
ls /usr/lib/x86_64-linux-gnu/dri/*_drv_video.so >/dev/null 2>&1 || { echo "ONTBREEKT: VA-API-drivers"; exit 1; }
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
A=$ASSETS
mkdir -p config/bootloaders
cp -r /usr/share/live/build/bootloaders/. config/bootloaders/
BL=config/bootloaders
ASSETS="$ASSETS" python3 - <<'PY'
import base64, os
a = os.environ['ASSETS']
b64 = base64.b64encode(open(a + '/logo-boot.png', 'rb').read()).decode()
t = open(a + '/splash.svg.in', encoding='utf-8').read().replace('@LOGO_B64@', b64)
open('config/bootloaders/syslinux_common/splash.svg', 'w', encoding='utf-8').write(t)
PY
cp "$A/live.cfg.in" "$BL/syslinux_common/live.cfg.in"
cp "$A/grub.cfg" "$BL/grub-pc/grub.cfg"
sed -i 's/^set default=0/set default=0\nset timeout=5/' "$BL/grub-pc/config.cfg"
sed -i "s/Live Boot Menu with GRUB/$ED_NAME/" "$BL/grub-pc/live-theme/theme.txt"
sed -i 's/@KEYMAP_SHORT@/Enter = starten  ·  e = opties  ·  c = opdrachtregel/' "$BL/grub-pc/live-theme/theme.txt"
sed -i 's/@TIMEOUT_NOTIFICATION_LONG@/Automatisch starten over %d s. Druk op een toets om te kiezen./' "$BL/grub-pc/live-theme/theme.txt"
sed -i "s/^menu title Boot menu/menu title $ED_NAME/" "$BL/syslinux_common/menu.cfg"
sed -i 's/^timeout 0/timeout 50/' "$BL/isolinux/isolinux.cfg"
sed -i 's/^menu tabmsg .*/menu tabmsg Enter = starten, Tab = opties/' "$BL/syslinux_common/stdmenu.cfg"

echo "configuratie klaar in $B"
