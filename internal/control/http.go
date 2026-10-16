package control

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"goppet/internal/config"
)

// StartHTTP starts a small local HTTP API for external triggers (Stream Deck,
// scripts, OBS, ...). It returns the running server so the caller can close it.
//
//	GET /                 -> usage text
//	GET /expressions      -> JSON list of expression names
//	GET /trigger?name=X&hold=500ms
func (c *Controller) StartHTTP(cfg config.HTTPConfig) (*http.Server, error) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "Goppet trigger API\n\nGET /expressions\nGET /trigger?name=<expression>&hold=<duration>\n")
	})

	mux.HandleFunc("/expressions", func(w http.ResponseWriter, r *http.Request) {
		names := make([]string, 0, len(c.cfg.Expressions))
		for _, e := range c.cfg.Expressions {
			names = append(names, e.Name)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(names)
	})

	mux.HandleFunc("/trigger", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "missing 'name' parameter", http.StatusBadRequest)
			return
		}
		if _, ok := c.cfg.FindExpression(name); !ok {
			http.Error(w, "unknown expression: "+name, http.StatusNotFound)
			return
		}

		hold := 500 * time.Millisecond
		if hs := r.URL.Query().Get("hold"); hs != "" {
			d, err := time.ParseDuration(hs)
			if err != nil {
				http.Error(w, "invalid 'hold': "+err.Error(), http.StatusBadRequest)
				return
			}
			hold = d
		}

		c.Trigger(name, hold)
		fmt.Fprintf(w, "triggered %s for %s\n", name, hold)
	})

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	// Give the listener a moment to bind so startup errors surface early.
	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return nil, err
		}
	case <-time.After(100 * time.Millisecond):
	}

	return srv, nil
}
