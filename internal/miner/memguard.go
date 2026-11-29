package miner

import (
	"context"
	"fmt"
	"time"
)

// Geheugenwacht. RandomX legt ruim 2 GB vast. Op een apparaat met weinig werkgeheugen (bijv. 4 GB) blijft er dan te weinig over
// voor het bureaublad en de browser: alles wordt traag (het systeem is alleen nog bezig geheugen vrij te maken) en een video kan niet meer bufferen.
// De wacht pauzeert het mijnen zodra het beschikbare geheugen te laag wordt, en gaat vanzelf weer verder als er echt ruimte is.
const (
	guardPollEvery    = 3 * time.Second
	guardPauseBelowMB = 150  // zo weinig beschikbaar (MB) terwijl er gemijnd wordt: pauzeren
	guardPauseAfter   = 2    // ... en dit aantal metingen achter elkaar (ca. 6 s), zodat een korte piek niet direct pauzeert
	guardResumeAtMB   = 2500 // pas weer verdergaan als zoveel beschikbaar is: RandomX heeft ca. 2,4 GB nodig
	guardResumeAfter  = 60 * time.Second
)

type guardAction int

const (
	guardNone guardAction = iota
	guardPause
	guardResume
)

// memGuard is de beslislogica (zonder processen of klokken), zodat hij te testen is.
type memGuard struct {
	lowPolls  int
	highSince time.Time
	paused    bool // door de wacht gepauzeerd
}

// step krijgt per meting: of de miner nu draait (gewenst en actief), en het beschikbare geheugen in MB. Meting 0 of lager = onbekend: niets doen.
func (g *memGuard) step(now time.Time, running bool, availMB int) guardAction {
	if availMB <= 0 {
		return guardNone
	}
	if g.paused {
		if running {
			// de gebruiker heeft zelf weer gestart: we laten het met rust en beginnen opnieuw te kijken
			g.paused = false
			g.lowPolls = 0
			g.highSince = time.Time{}
			return guardNone
		}
		if availMB >= guardResumeAtMB {
			if g.highSince.IsZero() {
				g.highSince = now
			}
			if now.Sub(g.highSince) >= guardResumeAfter {
				g.paused = false
				g.highSince = time.Time{}
				return guardResume
			}
		} else {
			g.highSince = time.Time{}
		}
		return guardNone
	}
	if !running {
		g.lowPolls = 0
		return guardNone
	}
	if availMB < guardPauseBelowMB {
		g.lowPolls++
		if g.lowPolls >= guardPauseAfter {
			g.lowPolls = 0
			g.paused = true
			g.highSince = time.Time{}
			return guardPause
		}
		return guardNone
	}
	g.lowPolls = 0
	return guardNone
}

// RunMemoryGuard draait tot ctx stopt en bewaakt het geheugen. available geeft het beschikbare geheugen in MB (0 = onbekend).
func (m *Manager) RunMemoryGuard(ctx context.Context, available func() int) {
	var g memGuard
	t := time.NewTicker(guardPollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		m.mu.Lock()
		running := m.desired && m.state == StateRunning
		m.mu.Unlock()
		avail := available()
		switch g.step(time.Now(), running, avail) {
		case guardPause:
			m.logs.add(fmt.Sprintf("[agent] mijnen gepauzeerd: weinig geheugen (%d MB beschikbaar). Het gaat vanzelf verder als er weer ruimte is.", avail))
			m.Stop()
			m.mu.Lock()
			m.pausedMemory = true // na Stop(): Stop zelf wist de vlag niet, alleen een nieuwe Start
			m.mu.Unlock()
		case guardResume:
			m.logs.add(fmt.Sprintf("[agent] weer genoeg geheugen (%d MB beschikbaar): mijnen gaat verder", avail))
			m.Start()
		}
	}
}
