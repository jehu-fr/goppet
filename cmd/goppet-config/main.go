// Command goppet-config is the Goppet configuration tool.
//
// It serves a small local web UI where you can drop in your images, map them
// to expressions, tune the audio/blink/idle settings, edit the resulting
// config.yaml and export a ready-to-build "pack" as a zip. Extract the zip
// into the repository's pack/ directory and run scripts/build.sh.
package main

import (
	"archive/zip"
	"embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"goppet/internal/config"
)

//go:embed index.html
var content embed.FS

var (
	flagAddr      = flag.String("addr", "127.0.0.1:8787", "address to listen on")
	flagNoBrowser = flag.Bool("no-browser", false, "do not open a browser automatically")
)

func main() {
	flag.Parse()
	log.SetFlags(0)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/export", handleExport)

	srv := &http.Server{
		Addr:              *flagAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	url := "http://" + *flagAddr
	log.Printf("Goppet config tool listening on %s", url)
	if !*flagNoBrowser {
		go func() {
			time.Sleep(200 * time.Millisecond)
			openBrowser(url)
		}()
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := content.ReadFile("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

// exportRequest is the payload sent by the browser when exporting a pack.
type exportRequest struct {
	YAML   string            `json:"yaml"`
	Images map[string]string `json:"images"` // filename -> data URL or base64
}

func handleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var req exportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	cfg := config.Default()
	if err := yaml.Unmarshal([]byte(req.YAML), &cfg); err != nil {
		http.Error(w, "config.yaml is invalid: "+err.Error(), http.StatusBadRequest)
		return
	}
	cfg.ApplyDefaults()
	if err := cfg.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Make sure every referenced image was uploaded.
	for _, e := range cfg.Expressions {
		if _, ok := req.Images[e.Image]; !ok {
			http.Error(w, fmt.Sprintf("missing image %q referenced by expression %q", e.Image, e.Name), http.StatusBadRequest)
			return
		}
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="goppet-pack.zip"`)

	zw := zip.NewWriter(w)
	defer zw.Close()

	// config.yaml
	f, err := zw.Create("config.yaml")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if _, err := f.Write([]byte(req.YAML)); err != nil {
		return
	}

	// images (deduplicated, in a stable order)
	written := map[string]bool{}
	fail := func(msg string) {
		// Headers already sent; nothing more we can do besides logging.
		log.Print(msg)
	}
	for _, e := range cfg.Expressions {
		if written[e.Image] {
			continue
		}
		data, err := decodeImage(req.Images[e.Image])
		if err != nil {
			fail(fmt.Sprintf("image %q: %v", e.Image, err))
			return
		}
		fimg, err := zw.Create(e.Image)
		if err != nil {
			fail(err.Error())
			return
		}
		if _, err := fimg.Write(data); err != nil {
			fail(err.Error())
			return
		}
		written[e.Image] = true
	}
}

// decodeImage accepts either a data URL ("data:image/png;base64,...") or bare
// base64 and returns the decoded bytes.
func decodeImage(s string) ([]byte, error) {
	if i := strings.Index(s, ","); strings.HasPrefix(s, "data:") && i >= 0 {
		s = s[i+1:]
	}
	return base64.StdEncoding.DecodeString(s)
}

func openBrowser(url string) {
	var name string
	var args []string
	switch runtime.GOOS {
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		name, args = "open", []string{url}
	default:
		name, args = "xdg-open", []string{url}
	}
	if err := exec.Command(name, args...).Start(); err != nil {
		log.Printf("could not open browser automatically: %v", err)
	}
}
