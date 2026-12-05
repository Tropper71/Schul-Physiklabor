// Schul-Physiklabor für Windows: startet einen lokalen Webserver und öffnet
// das Labor als eigenes Fenster in Microsoft Edge (oder Google Chrome).
// Keine Installation nötig, alle Daten liegen im Ordner neben der .exe.
package main

import (
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

//go:embed labor.html
var page []byte

var lastPing atomic.Int64

func msgBox(text string) {
	u := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("Schul-Physiklabor")
	u.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40)
}

func findBrowser() string {
	var cands []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		cands = append(cands,
			filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(base, `Google\Chrome\Application\chrome.exe`))
	}
	for _, c := range cands {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// Datenordner neben der .exe (portabel); falls dort nicht beschreibbar, im Benutzerprofil
func dataDir() string {
	exe, _ := os.Executable()
	d := filepath.Join(filepath.Dir(exe), "Schul-Physiklabor-Daten")
	if os.MkdirAll(d, 0o755) == nil {
		probe := filepath.Join(d, ".test")
		if f, err := os.Create(probe); err == nil {
			f.Close()
			os.Remove(probe)
			return d
		}
	}
	d = filepath.Join(os.Getenv("LOCALAPPDATA"), "Schul-Physiklabor")
	os.MkdirAll(d, 0o755)
	return d
}

func main() {
	// Fester Port, damit gespeicherte Schaltungen (localStorage) erhalten bleiben
	ln, err := net.Listen("tcp", "127.0.0.1:47811")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			msgBox("Der lokale Server konnte nicht gestartet werden:\n" + err.Error())
			return
		}
	}
	url := fmt.Sprintf("http://%s/", ln.Addr().String())
	lastPing.Store(time.Now().Unix())

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().Unix())
		w.WriteHeader(204)
	})
	go http.Serve(ln, mux)

	browser := findBrowser()
	if browser != "" {
		prof := filepath.Join(dataDir(), "Browserprofil")
		cmd := exec.Command(browser, "--app="+url, "--user-data-dir="+prof,
			"--no-first-run", "--no-default-browser-check", "--disable-sync",
			"--start-maximized")
		if cmd.Start() == nil {
			done := make(chan struct{})
			go func() { cmd.Wait(); close(done) }()
			watch(done)
			return
		}
	}
	// Ersatz: Standardbrowser öffnen
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	watch(nil)
}

// Beenden, wenn das Browserfenster geschlossen ist (Prozessende oder keine Lebenszeichen der Seite mehr)
func watch(done chan struct{}) {
	t := time.NewTicker(5 * time.Second)
	start := time.Now()
	for {
		select {
		case <-done:
			// Edge kann die Seite an einen bereits laufenden Prozess übergeben; dann über Lebenszeichen weiter
			if time.Since(start) > 10*time.Second {
				return
			}
			done = nil
		case <-t.C:
			if time.Since(start) > 40*time.Second && time.Now().Unix()-lastPing.Load() > 25 {
				return
			}
		}
	}
}
