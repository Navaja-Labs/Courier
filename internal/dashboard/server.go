package dashboard

import (
	"embed"
	"fmt"
	"net"
	"net/http"
	"time"
)

//go:embed index.html
var assets embed.FS

// Serve starts the local dashboard. It intentionally binds to loopback only;
// remote access will require a separately designed, authenticated transport.
func Serve(addr string) error {
	if addr == "" {
		addr = "127.0.0.1:8765"
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid dashboard address: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("dashboard only accepts loopback addresses (127.0.0.1)")
	}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServer(http.FS(assets)))
	server := &http.Server{
		Addr:              addr,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Printf("Navaja Courier dashboard: http://%s\nPress Ctrl+C to stop.\n", addr)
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
