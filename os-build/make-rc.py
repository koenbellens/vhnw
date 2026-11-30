#!/usr/bin/env python3
"""Maakt de openbox-configuratie voor VHNW Mining-OS uit de standaard rc.xml van Debian.

- onderaan 52 px vrij (de taakbalk van het bureaublad), zodat app-vensters die niet bedekken;
- het bureaublad-venster (class vhnw-desktop) zonder rand, onderaan de stapel (de afmeting zet xinitrc op het hele scherm);
- app-vensters (class vhnw-app) gemaximaliseerd, bovenop, met titelbalk (verplaatsen/sluiten).
"""
import re
import sys

src = open("/etc/xdg/openbox/rc.xml", encoding="utf-8").read()

# 1) marges
src, n = re.subn(r"<margins>.*?</margins>",
                 "<margins><top>0</top><bottom>52</bottom><left>0</left><right>0</right></margins>", src, flags=re.S)
assert n == 1, "margins niet gevonden"

# 2) regels per applicatie
apps = """<applications>
    <application class="vhnw-desktop">
      <layer>below</layer>
      <decor>no</decor>
      <skip_taskbar>yes</skip_taskbar>
      <skip_pager>yes</skip_pager>
      <fullscreen>no</fullscreen>
      <maximized>no</maximized>
    </application>
    <application class="vhnw-app">
      <layer>normal</layer>
      <decor>yes</decor>
      <maximized>yes</maximized>
      <focus>yes</focus>
    </application>
    <!-- LibreOffice (Desktop): alleen de hoofdvensters gemaximaliseerd; dialoogvensters (type dialog) blijven gewoon klein -->
    <application class="libreoffice-*" type="normal">
      <layer>normal</layer>
      <decor>yes</decor>
      <maximized>yes</maximized>
      <focus>yes</focus>
    </application>
  </applications>"""
src, n = re.subn(r"<applications>.*?</applications>", apps, src, flags=re.S)
assert n == 1, "applications niet gevonden"

# 3) een desktop, Alt+Tab blijft werken
src = re.sub(r"<number>\d+</number>", "<number>1</number>", src, count=1)

# 4) volume- en helderheidstoetsen (bijv. de bovenste toetsenrij van een Chromebook)
keys = ""
for key, arg in [("XF86AudioRaiseVolume", "vol-up"), ("XF86AudioLowerVolume", "vol-down"), ("XF86AudioMute", "vol-mute"),
                 ("XF86MonBrightnessUp", "bright-up"), ("XF86MonBrightnessDown", "bright-down")]:
    keys += ('  <keybind key="%s">
    <action name="Execute"><command>/usr/local/bin/vhnw-key %s</command></action>
  </keybind>
' % (key, arg))
src, n = re.subn(r"</keyboard>", keys + "</keyboard>", src, count=1)
assert n == 1, "keyboard niet gevonden"

open(sys.argv[1], "w", encoding="utf-8").write(src)
print("rc.xml geschreven:", sys.argv[1], len(src), "bytes")
