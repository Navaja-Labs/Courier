package dashboard

import (
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

//go:embed index.html
var assets embed.FS

// Serve starts the dashboard. LAN access is opt-in and serves only the
// read-only prototype; pairing and remote control are not implemented.
func Serve(addr string, allowLAN bool) error {
	if addr == "" {
		addr = "127.0.0.1:8765"
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid dashboard address: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("dashboard address must use an IP address")
	}
	if !ip.IsLoopback() {
		if !allowLAN || !ip.IsUnspecified() {
			return fmt.Errorf("LAN binding requires --lan and address 0.0.0.0:PORT")
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"service": "Navaja Courier",
			"status": "online",
			"mode": "lan-preview",
			"remote_desktop": false,
		})
	})
	mux.Handle("GET /", http.FileServer(http.FS(assets)))
	server := &http.Server{
		Addr:              addr,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	mode := "local"
	if !ip.IsLoopback() {
		mode = "LAN preview (read-only; no remote control)"
	}
	fmt.Printf("Navaja Courier dashboard (%s): http://%s\nPress Ctrl+C to stop.\n", mode, addr)
	return server.ListenAndServe()
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline';")
		next.ServeHTTP(w, r)
	})
}
