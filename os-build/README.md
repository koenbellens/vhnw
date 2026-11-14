# VHNW Mining-OS: de ISO bouwen

Een Debian 12 live-/installatie-ISO (UEFI en BIOS) die direct start in het VHNW-bureaublad en mijnt op de VBNW P2Pool.
Het bureaublad (taakbalk, startmenu, instellingen, WiFi, apps, installeren op schijf) zit in `internal/web` van deze repo.

## Wat zit erin

| Onderdeel | Wat |
|---|---|
| Basis | Debian 12 (bookworm), kernel 6.12 uit backports, firmware voor Intel WiFi en Intel-GPU (`firmware-intel-graphics`) |
| Miner | `vhnw-agent` (Go, uit deze repo) + officiële `xmrig` 6.26 (static) |
| Scherm | Xorg + openbox + Chromium. Het bureaublad is een rand-loos Chromium-venster (`--app`) op de onderste laag; apps (Handelen, Forum, VBNW, Mining-hub, Internet) zijn losse Chromium-vensters erboven |
| Opstartmenu | eigen thema (VBNW.NL-logo), Nederlandse opties, 5 s timeout, UEFI (GRUB) en BIOS (syslinux) |
| Installeren | `vhnw-install` (ook via Start > Installeren op schijf): GPT, ESP, ext4, GRUB voor UEFI en BIOS, nieuwe SSH-hostsleutels |
| Beveiliging | SSH alleen met sleutel, geen root-login, geen vast wachtwoord; sudo alleen voor `nmcli`, `vhnw-install`, `systemctl`, `poweroff`, `reboot`. De agent laat alles wat iets wijzigt alleen toe vanaf de machine zelf (loopback) |

## Mappen

```
os-build/
  prepare.sh        maakt de live-build-configuratie (lb config + pakketten + bestanden)
  make-rc.py        maakt de openbox-configuratie uit de standaard van Debian
  assets/           bestanden die in de ISO komen (scripts, units, menu, logo, rc.xml, xinitrc)
  tools/            test-hulpen (QEMU, GUI in Xvfb, beveiliging van de agent)
```

## Bouwen (zo draaien wij het op welkomhome)

De bouw heeft root nodig en gebruikt daarom een **privileged LXD-container** met Debian 12 (`vhnw-build`),
gekoppeld aan een gedeelde map `/srv/vhnw`. Op een gewone Debian 12-machine met root kan het ook direct.

1. Pakketten in de container: `live-build debootstrap xorriso squashfs-tools grub-efi-amd64-bin grub-pc-bin grub-common mtools dosfstools syslinux syslinux-common isolinux git curl rsync python3`, plus Go 1.26 (officiele tarball, controleer de sha256).
2. Agent bouwen: `CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /srv/vhnw/out/vhnw-agent ./cmd/vhnw-agent`
3. xmrig: de officiele static release naar `/srv/vhnw/out/xmrig` (executable).
4. Het hub-token naar `/srv/vhnw/secrets/hub-token` (alleen leesbaar voor root; **nooit in git**; haal het op de hub-server met `php -r 'require "/etc/vhnw/hub-config.php"; echo VHNW_HUB_TOKEN;'`).
5. Je SSH-publieke sleutel voor beheer naar `/srv/vhnw/ssh/authorized_keys`.
6. Zet de inhoud van `os-build/assets/` in `/srv/vhnw/assets/` en `prepare.sh` in `/srv/vhnw/`.
7. `bash /srv/vhnw/prepare.sh` en daarna `cd /srv/vhnw/os-build && lb build`. Resultaat: `live-image-amd64.hybrid.iso`.
8. Schrijf de ISO naar USB met Rufus in **DD-modus** (het is een hybride-image).

## Testen zonder echte laptop

`tools/qemu-test.sh` start de ISO in QEMU met UEFI (in de container met `/dev/kvm`), maakt schermafbeeldingen (`shot`),
typt toetsen (`keys`, `key`) en start vanaf een virtuele schijf (`disk`). `tools/test-agent.sh` test de beveiliging
van de agent (22 controles), `tools/test-gui.sh` test het venstergedrag in Xvfb en `tools/verify-installed.sh`
controleert SSH en agent op een geinstalleerde machine.

## Bekende valkuilen

- **GPU-firmware:** in de firmware uit backports (20250410) zit de Intel-GPU-firmware in `firmware-intel-graphics`. Zonder dat pakket blijft het scherm zwart op de N100. `prepare.sh` laat de bouw falen als `tgl_guc_70.bin` of `adlp_guc_70.bin` ontbreekt.
- **`firmware-linux`** (metapakket) niet gebruiken: het trekt Nvidia-firmware mee die botst met de backports-firmware.
- **Bureaublad-venster:** openbox houdt vensters binnen de vrije ruimte (52 px onderaan blijft vrij voor de taakbalk). `xinitrc` zet het bureaublad daarom zelf op het hele scherm met `wmctrl -e`, doorlopend.
- **Trage USB-sticks:** "Unable to find a medium containing a live file system" betekent meestal een trage of slechte stick. Probeer de menu-optie met 30 s wachttijd, of een andere stick.
- **QEMU en de muis:** de muis laat zich in QEMU niet betrouwbaar aansturen. Test met het toetsenbord (Tab, Enter).
- **Shell en backslashes:** schrijf scripts niet via heredocs in een `sh -c`; dat verminkt backslashes.

## Niet in de ISO, bewust

Geen vaste wachtwoorden, geen debug-eindpunt, geen NOPASSWD-sudo voor alles, geen hub-token in git.
Het hub-token zit wel in de gebouwde ISO (`/etc/vhnw/config.json`, root-only). Deel die ISO daarom niet; voor andere leden
is later een eigen aanmeld-methode nodig.
