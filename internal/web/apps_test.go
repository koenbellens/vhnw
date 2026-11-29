package web

import "testing"

func TestWmctrlRegexAndKind(t *testing.T) {
	cases := []struct {
		line, id, title, kind string
	}{
		// Chromium: de klasse-kolom bevat spaties en het pad
		{"0x04000007  0 chromium (/home/vhnw/.config/vhnw-apps).vhnw-app  vhnw-desktop Handelen · VBNW", "0x04000007", "Handelen · VBNW", ""},
		// PCManFM met --class=vhnw-app: res_name "pcmanfm"
		{"0x05200003  0 pcmanfm.vhnw-app                    vhnw-desktop vhnw", "0x05200003", "vhnw", "files"},
	}
	for _, c := range cases {
		m := wmctrlRe.FindStringSubmatch(c.line)
		if m == nil {
			t.Fatalf("geen match: %q", c.line)
		}
		if m[1] != c.id || m[5] != c.title || windowKind(m[3]) != c.kind {
			t.Errorf("%q -> id=%q titel=%q soort=%q (verwacht %q %q %q)", c.line, m[1], m[5], windowKind(m[3]), c.id, c.title, c.kind)
		}
	}
	// het bureaublad zelf en andere vensters horen er nooit tussen
	for _, line := range []string{
		"0x03a00003  0 chromium (/home/vhnw/.config/vhnw-desktop).vhnw-desktop  vhnw-desktop VHNW Mining-OS",
		"0x04c00003  0 Navigator.Firefox  vhnw-desktop Iets anders",
	} {
		if wmctrlRe.MatchString(line) {
			t.Errorf("mag niet matchen: %q", line)
		}
	}
}

func TestOfficeWindowsAndTypes(t *testing.T) {
	lines := []struct {
		line, id, title string
		match           bool
	}{
		{"0x04800003  0 libreoffice-writer.libreoffice-writer  vhnw-desktop Naamloos 1 - LibreOffice Writer", "0x04800003", "Naamloos 1 - LibreOffice Writer", true},
		{"0x04a00003  0 soffice.bin.libreoffice-calc  vhnw-desktop begroting.xlsx - LibreOffice Calc", "0x04a00003", "begroting.xlsx - LibreOffice Calc", true},
		{"0x03a00003  0 chromium.vhnw-desktop  vhnw-desktop VHNW", "", "", false},
	}
	for _, c := range lines {
		m := officeRe.FindStringSubmatch(c.line)
		if (m != nil) != c.match {
			t.Fatalf("%q: match=%v, verwacht %v", c.line, m != nil, c.match)
		}
		if c.match && (m[1] != c.id || m[4] != c.title) {
			t.Errorf("%q -> id=%q titel=%q (verwacht %q %q)", c.line, m[1], m[4], c.id, c.title)
		}
	}
	mainTypes := []string{"_NET_WM_WINDOW_TYPE(ATOM) = _NET_WM_WINDOW_TYPE_NORMAL", "", "_NET_WM_WINDOW_TYPE:  not found."}
	for _, tp := range mainTypes {
		if !isMainWindow(tp) {
			t.Errorf("%q hoort een hoofdvenster te zijn", tp)
		}
	}
	for _, tp := range []string{"_NET_WM_WINDOW_TYPE(ATOM) = _NET_WM_WINDOW_TYPE_DIALOG", "_NET_WM_WINDOW_TYPE(ATOM) = _NET_WM_WINDOW_TYPE_SPLASH", "_NET_WM_WINDOW_TYPE(ATOM) = _NET_WM_WINDOW_TYPE_POPUP_MENU, _NET_WM_WINDOW_TYPE_MENU"} {
		if isMainWindow(tp) {
			t.Errorf("%q mag geen hoofdvenster zijn", tp)
		}
	}
	for _, k := range []string{"tekst", "rekenblad"} {
		d, ok := appDefs[k]
		if !ok || !d.Native || !d.DesktopOnly || d.Cmd[0] != "soffice" {
			t.Errorf("%s niet goed gedefinieerd: %+v", k, d)
		}
	}
}

func TestFilesAppIsDesktopOnlyAndNative(t *testing.T) {
	d, ok := appDefs["bestanden"]
	if !ok || !d.Native || !d.DesktopOnly || !d.OpenHome || len(d.Cmd) < 3 {
		t.Fatalf("bestanden-app niet goed gedefinieerd: %+v", d)
	}
	found := false
	for _, a := range d.Cmd {
		if a == "--class="+appClass {
			found = true
		}
	}
	if !found {
		t.Error("de bestandsbeheerder moet --class=vhnw-app krijgen, anders ziet de taakbalk het venster niet")
	}
	for _, k := range []string{"handel", "forum", "vbnw", "hub", "internet"} {
		if appDefs[k].Native || appDefs[k].DesktopOnly {
			t.Errorf("%s hoort een gewone browser-app te zijn", k)
		}
	}
}
