// Command vhnw-agent is de mining-agent van "Van Hash Naar Winst".
//
// Het beheert XMRig (start/stop + watchdog) en serveert een web-UI met een
// grote start/stop-knop en live statistieken. Bedoeld om op een oude laptop of
// Raspberry Pi te draaien.
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/koenbellens/vhnw/internal/community"
	"github.com/koenbellens/vhnw/internal/config"
	"github.com/koenbellens/vhnw/internal/miner"
	"github.com/koenbellens/vhnw/internal/system"
	"github.com/koenbellens/vhnw/internal/updates"
	"github.com/koenbellens/vhnw/internal/web"
)

// agentVersion wordt meegestuurd in de community-heartbeat.
const agentVersion = "v1"

// procUptime geeft de tijd sinds het opstarten (0 als dat niet te lezen is, bijv. op Windows).
func procUptime() time.Duration {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	if len(f) == 0 {
		return 0
	}
	secs, err := strconv.ParseFloat(f[0], 64)
	if err != nil {
		return 0
	}
	return time.Duration(secs * float64(time.Second))
}

// Onder deze hoeveelheid werkgeheugen (in MB) mijnt het apparaat niet vanzelf (RandomX legt 2,3 GB vast; een "4 GB"-laptop meldt ca. 3,6 GB).
const lowRAMLimitMB = 5000

func main() {
	configPath := flag.String("config", "config.json", "pad naar het configuratiebestand")
	addr := flag.String("addr", "", "overschrijf het luisteradres van de web-UI (host:poort)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("config laden mislukt: %v", err)
	}

	// Geef dit apparaat een stabiele id zodra community-rapportage aanstaat,
	// zodat de hub het steeds als hetzelfde apparaat herkent.
	if cfg.Community.Enabled && cfg.Community.DeviceID == "" {
		cfg.Community.DeviceID = community.NewDeviceID()
		if err := cfg.Save(*configPath); err != nil {
			log.Printf("device-id opslaan mislukt: %v", err)
		}
	}

	// Weinig werkgeheugen: mijnen niet vanzelf starten (eenmalige controle; de keuze van de gebruiker blijft daarna staan).
	if cfg.LowRAMGuard && !cfg.LowRAMChecked {
		if mb := system.TotalMemoryMB(); mb > 0 {
			if mb < lowRAMLimitMB && cfg.AutoStart {
				cfg.AutoStart = false
				log.Printf("weinig geheugen (%d MB): mijnen start niet automatisch; zet dit zelf aan in Instellingen als je dat wilt", mb)
			}
			cfg.LowRAMChecked = true
			if err := cfg.Save(*configPath); err != nil {
				log.Printf("instelling opslaan mislukt: %v", err)
			}
		}
	}

	mgr := miner.New(cfg)
	srv := web.New(mgr, *configPath)

	// Updates (Debian): alleen op een VHNW-systeem (daar staat /etc/vhnw/edition). Mining start in stand "auto", Desktop in "melden".
	var upd *updates.Manager
	if ed, err := os.ReadFile("/etc/vhnw/edition"); err == nil {
		edition := strings.TrimSpace(string(ed))
		def := updates.ModeAuto
		if edition == "desktop" {
			def = updates.ModeNotify
		}
		upd = updates.New(updates.Config{
			SettingsPath: "/etc/vhnw/updates.json",
			StatePath:    "/var/lib/vhnw/updates-state.json",
			DefaultMode:  def,
			AutoReboot:   edition != "desktop", // een onbeheerde miner herstart 's nachts zelf als een update dat vraagt; een Desktop nooit
			Live:         web.IsLiveSystem,
			Uptime:       procUptime,
			Running: func() string {
				b, _ := os.ReadFile("/proc/sys/kernel/osrelease")
				return strings.TrimSpace(string(b))
			},
			Kernels: updates.InstalledKernels,
			Reboot:  func() error { return exec.Command("systemctl", "reboot").Run() },
		})
		srv.SetUpdates(upd)
	}

	listenAddr := net.JoinHostPort(cfg.WebHost, strconv.Itoa(cfg.WebPort))
	if *addr != "" {
		listenAddr = *addr
	}

	httpServer := &http.Server{
		Addr:              listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	if cfg.AutoStart {
		if err := cfg.Validate(); err != nil {
			log.Printf("auto-start overgeslagen: %v", err)
		} else {
			log.Print("auto-start: miner wordt gestart")
			mgr.Start()
		}
	}

	go func() {
		log.Printf("VHNW miner-agent luistert op http://%s", listenAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("web-server fout: %v", err)
		}
	}()

	// Community-rapportage: stuur periodiek de status naar de centrale hub.
	reporterCtx, stopReporter := context.WithCancel(context.Background())
	defer stopReporter()
	go community.NewReporter(mgr, mgr.Config, agentVersion).Run(reporterCtx)

	// Geheugenwacht (alleen waar de config dat vraagt, dus op het VHNW-bureaublad): pauzeert het mijnen bij te weinig geheugen.
	if cfg.LowRAMGuard {
		go mgr.RunMemoryGuard(reporterCtx, system.AvailableMemoryMB)
	}
	if upd != nil {
		go upd.Run(reporterCtx)
		go srv.RunScreens(reporterCtx)
	}

	// Netjes afsluiten bij Ctrl-C of SIGTERM.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Print("afsluiten: miner stoppen…")
	stopReporter()
	mgr.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}
