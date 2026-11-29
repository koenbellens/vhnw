package miner

import (
	"testing"
	"time"
)

func TestMemGuardPausesAfterTwoLowReadings(t *testing.T) {
	var g memGuard
	now := time.Unix(1000, 0)
	if a := g.step(now, true, 100); a != guardNone {
		t.Fatalf("eerste lage meting mag nog niet pauzeren, kreeg %v", a)
	}
	if a := g.step(now.Add(3*time.Second), true, 90); a != guardPause {
		t.Fatalf("tweede lage meting moet pauzeren, kreeg %v", a)
	}
}

func TestMemGuardShortSpikeDoesNotPause(t *testing.T) {
	var g memGuard
	now := time.Unix(1000, 0)
	g.step(now, true, 100)
	g.step(now.Add(3*time.Second), true, 800) // herstel: teller terug
	if a := g.step(now.Add(6*time.Second), true, 100); a != guardNone {
		t.Fatalf("losse piek mag niet pauzeren, kreeg %v", a)
	}
}

func TestMemGuardDoesNothingWhenNotRunningOrUnknown(t *testing.T) {
	var g memGuard
	now := time.Unix(1000, 0)
	for i := 0; i < 5; i++ {
		if a := g.step(now.Add(time.Duration(i)*3*time.Second), false, 10); a != guardNone {
			t.Fatalf("zonder mijner geen actie, kreeg %v", a)
		}
	}
	for i := 0; i < 5; i++ {
		if a := g.step(now.Add(time.Duration(i)*3*time.Second), true, 0); a != guardNone {
			t.Fatalf("onbekend geheugen (0): geen actie, kreeg %v", a)
		}
	}
}

func TestMemGuardResumesOnlyAfterSustainedFreeMemory(t *testing.T) {
	var g memGuard
	now := time.Unix(1000, 0)
	g.step(now, true, 50)
	if a := g.step(now.Add(3*time.Second), true, 50); a != guardPause {
		t.Fatalf("verwachtte pauze, kreeg %v", a)
	}
	// nu gepauzeerd (miner draait niet meer): 2400 MB is te weinig om verder te gaan
	t0 := now.Add(10 * time.Second)
	if a := g.step(t0, false, 2400); a != guardNone {
		t.Fatalf("2400 MB is te weinig, kreeg %v", a)
	}
	// genoeg geheugen, maar nog niet lang genoeg
	if a := g.step(t0.Add(3*time.Second), false, 2900); a != guardNone {
		t.Fatalf("nog te kort genoeg geheugen, kreeg %v", a)
	}
	if a := g.step(t0.Add(30*time.Second), false, 2900); a != guardNone {
		t.Fatalf("30 s is nog te kort, kreeg %v", a)
	}
	// een dip zet de klok terug
	if a := g.step(t0.Add(40*time.Second), false, 1000); a != guardNone {
		t.Fatalf("dip: geen actie, kreeg %v", a)
	}
	if a := g.step(t0.Add(45*time.Second), false, 2900); a != guardNone {
		t.Fatalf("klok moet opnieuw beginnen, kreeg %v", a)
	}
	if a := g.step(t0.Add(45*time.Second+guardResumeAfter), false, 2900); a != guardResume {
		t.Fatalf("na 60 s genoeg geheugen moet hij verdergaan, kreeg %v", a)
	}
}

func TestMemGuardUserStartCancelsPause(t *testing.T) {
	var g memGuard
	now := time.Unix(1000, 0)
	g.step(now, true, 50)
	g.step(now.Add(3*time.Second), true, 50) // pauze
	// de gebruiker start zelf weer: running=true terwijl gepauzeerd
	if a := g.step(now.Add(20*time.Second), true, 1500); a != guardNone {
		t.Fatalf("handmatige start: geen actie, kreeg %v", a)
	}
	if g.paused {
		t.Fatal("pauze moet opgeheven zijn na handmatige start")
	}
	// en bij opnieuw te weinig geheugen pauzeert de wacht weer
	g.step(now.Add(23*time.Second), true, 60)
	if a := g.step(now.Add(26*time.Second), true, 60); a != guardPause {
		t.Fatalf("opnieuw pauzeren verwacht, kreeg %v", a)
	}
}
