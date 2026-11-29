package web

import (
	"strings"
	"testing"
)

func TestCheckNewPassword(t *testing.T) {
	ok := []string{"12345678", "een wachtwoord met spaties", "ünïcödé-wachtwoord", strings.Repeat("a", 128), "met:dubbele:punt"}
	for _, pw := range ok {
		if msg := checkNewPassword(pw); msg != "" {
			t.Errorf("%q moet goed zijn, kreeg: %s", pw, msg)
		}
	}
	bad := map[string]string{
		"":                           "leeg",
		"kort":                       "te kort",
		"1234567":                    "7 tekens",
		strings.Repeat("a", 129):     "te lang",
		"goed genoeg\nrood":          "regeleinde",
		"goed genoeg\x00nul":         "nul-teken",
		"goed genoeg\rterug":         "wagenterugloop",
		"goed genoeg\x7fverwijderen": "DEL",
	}
	for pw, why := range bad {
		if msg := checkNewPassword(pw); msg == "" {
			t.Errorf("%q (%s) moet geweigerd worden", pw, why)
		}
	}
}
