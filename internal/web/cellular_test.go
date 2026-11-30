package web

import "testing"

const mmcliSample = `{"modem":{"3gpp":{"operator-name":"Odido"},"generic":{"access-technologies":["lte"],"signal-quality":{"recent":"no","value":"12"},"sim":"/org/freedesktop/ModemManager1/SIM/0","state":"registered","unlock-required":"sim-pin2"}}}`

func TestParseMmcli(t *testing.T) {
	st, ok := parseMmcli(mmcliSample)
	if !ok || !st.Available || st.State != "registered" || st.Operator != "Odido" || st.Tech != "lte" || st.Signal != 12 {
		t.Fatalf("verkeerd gelezen: %+v ok=%v", st, ok)
	}
	if st.Locked || st.NoSIM {
		t.Fatalf("sim-pin2 is geen pincodevraag: %+v", st)
	}
}

func TestParseMmcliLockedAndNoSIM(t *testing.T) {
	st, _ := parseMmcli(`{"modem":{"3gpp":{"operator-name":"--"},"generic":{"access-technologies":[],"signal-quality":{"value":"0"},"sim":"--","state":"locked","unlock-required":"sim-pin"}}}`)
	if !st.Locked || !st.NoSIM || st.Operator != "" {
		t.Fatalf("locked/no sim: %+v", st)
	}
}

func TestParseMmcliGarbage(t *testing.T) {
	if _, ok := parseMmcli("error: couldn't find modem"); ok {
		t.Fatal("rommel hoort geen modem op te leveren")
	}
}

func TestLoginOK(t *testing.T) {
	if !loginOK("") || !loginOK("p@ss w0rd!") {
		t.Fatal("gewone tekst hoort geldig te zijn")
	}
	if loginOK("a\nb") || loginOK("x\x00") || loginOK(string(make([]byte, 65))) {
		t.Fatal("stuurtekens en te lange tekst horen geweigerd te worden")
	}
}

func TestAPNValidation(t *testing.T) {
	for _, ok := range []string{"internet", "web.vodafone.nl", "a-b_c"} {
		if !apnRe.MatchString(ok) {
			t.Fatalf("%q hoort geldig te zijn", ok)
		}
	}
	for _, bad := range []string{"", "a b", "x;rm", "a/b", "$(id)"} {
		if apnRe.MatchString(bad) {
			t.Fatalf("%q hoort ongeldig te zijn", bad)
		}
	}
}
