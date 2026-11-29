-- Samsung Galaxy Chromebook Go (SOF jsl_da7219): Debian heeft geen UCM-profiel voor deze kaart,
-- dus gebruiken we het Pro Audio-profiel en maken we de ingebouwde speakers de standaard.
local card = "alsa_card.pci-0000_00_1f.3-platform-jsl_da7219_def"
local base = "pci-0000_00_1f.3-platform-jsl_da7219_def"

table.insert(alsa_monitor.rules, {
  matches = {{{ "device.name", "equals", card }}},
  apply_properties = { ["api.alsa.use-acp"] = false },
})
table.insert(alsa_monitor.rules, {
  matches = {{{ "node.name", "equals", "alsa_output." .. base .. ".playback.0.0" }}},
  apply_properties = { ["priority.session"] = 3000, ["priority.driver"] = 3000, ["node.nick"] = "Speakers", ["node.description"] = "Ingebouwde speakers" },
})
table.insert(alsa_monitor.rules, {
  matches = {{{ "node.name", "equals", "alsa_output." .. base .. ".playback.1.0" }}},
  apply_properties = { ["priority.session"] = 2900, ["priority.driver"] = 2900, ["node.nick"] = "Headset", ["node.description"] = "Koptelefoonaansluiting" },
})
-- HDMI-uitgangen en microfoons van deze kaart uit: de microfoon geeft fouten en HDMI is hier niet bruikbaar
for _, n in ipairs({ "playback.2.0", "playback.3.0", "playback.4.0" }) do
  table.insert(alsa_monitor.rules, {
    matches = {{{ "node.name", "equals", "alsa_output." .. base .. "." .. n }}},
    apply_properties = { ["node.disabled"] = true },
  })
end
table.insert(alsa_monitor.rules, {
  matches = {{{ "node.name", "matches", "alsa_input." .. base .. ".*" }}},
  apply_properties = { ["node.disabled"] = true },
})
