package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
	"astrocontroller/server"
	"astrocontroller/simulator"
)

func listen(port int) net.Listener {
	l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		log.Fatal(err)
	}
	return l
}

func main() {
	real := flag.Bool("real", false, "isolated read-only diagnostics (hardware blocked, loopback only)")
	demo := flag.Bool("demo", false, "start the isolated simulation (required)")
	jog := flag.Bool("jog", false, "start the local SkyPortal Jog UI")
	nic := flag.String("skyportal-interface", "", "connected SkyPortal Wi-Fi interface for --jog")
	port := flag.Int("port", 8765, "local Web port")
	tcp := flag.Int("sim-port", 0, "optional local read-only AUX simulator port (0 disables)")
	dir := flag.String("config-dir", "", "parent of the preferences directory")
	delay := flag.Duration("sim-delay", 0, "TCP simulator response delay")
	fault := flag.String("sim-fault", "", "TCP simulator: echo, corrupt, drop, disconnect")
	minor := flag.Uint("sim-minor", 7, "simulated MC 5.xx minor version, 0-99")
	flag.Parse()
	modes := 0
	for _, enabled := range []bool{*demo, *real, *jog} {
		if enabled {
			modes++
		}
	}
	if modes != 1 || flag.NArg() != 0 || (!*demo && *tcp != 0) || (!*jog && *nic != "") {
		log.Fatal("select exactly one of --demo, --real or --jog. --sim-port is Demo only.")
	}
	if *jog && *nic == "" {
		log.Fatal("--jog requires --skyportal-interface")
	}
	if *minor > 99 || *delay < 0 || *delay > 4*time.Second {
		log.Fatal("invalid simulator options")
	}
	usingDefaultDir := *dir == ""
	if usingDefaultDir {
		base, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		*dir = filepath.Join(base, "AstroController")
	}
	if *jog {
		reportDir := filepath.Join(*dir, "jog", "reports")
		if usingDefaultDir {
			var err error
			reportDir, err = defaultReportDir(*dir)
			if err != nil {
				log.Fatal(err)
			}
		}
		if err := serveDesktopJog(listen(*port), *dir, *nic, reportDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *real {
		l := listen(*port)
		number := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
		app, err := server.NewReadOnly(number, filepath.Join(*dir, "real", "devices.json"))
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("AstroController v%s READ ONLY · hardware blocked · http://localhost:%s", server.Version, number)
		serve(l, app)
		return
	}
	version := fmt.Sprintf("5.%02d", *minor)
	motor := &simulator.Motor{Firmware: [2]string{version, version}}
	sup := safety.New(motor, time.Now)
	go func() {
		ticker := time.NewTicker(25 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			sup.Check()
		}
	}()
	l := listen(*port)
	number := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	app, err := server.New(number, filepath.Join(*dir, "demo", "preferences.json"), sup)
	if err != nil {
		log.Fatal(err)
	}
	if *tcp != 0 {
		t := simulator.TCP{Position: func() mount.Position { return sup.Status("").Position }, Versions: [2][2]byte{{5, byte(*minor)}, {5, byte(*minor)}}, Delay: *delay}
		switch *fault {
		case "echo":
			t.Echo = true
		case "corrupt":
			t.Corrupt = true
		case "drop":
			t.Drop = true
		case "disconnect":
			t.Disconnect = true
		case "":
		default:
			log.Fatal("invalid sim-fault")
		}
		aux := listen(*tcp)
		log.Printf("DEMO read-only AUX simulator %s", aux.Addr())
		go func() { log.Fatal(t.Serve(aux)) }()
	}
	log.Printf("AstroController v%s DEMO http://localhost:%s", server.Version, number)
	serve(l, app)
}
func serve(l net.Listener, app *server.Server) {
	srv := http.Server{Handler: app, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	log.Fatal(srv.Serve(l))
}
