package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"proxy-project/pkg/config"
	"proxy-project/pkg/middleware"
	"proxy-project/pkg/proxy"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %s", err))
	}

	// 2. Setup Router
	mux := http.NewServeMux()

	// Public: Admin Panel (Protected)
	adminMux := http.NewServeMux()
	adminMux.HandleFunc("/set-target", handleSetTarget(cfg))
	adminMux.HandleFunc("/", handleIndex(cfg))

	mux.Handle("/admin", middleware.BasicAuth(cfg.Admin.Username, cfg.Admin.Password, adminMux))

	// Public: The Proxy itself
	proxyServer, err := proxy.NewProxyServer(cfg.Proxy.TargetURL, !cfg.Proxy.TLSVerify)
	if err != nil {
		panic(fmt.Sprintf("Failed to create proxy: %s", err))
	}

	// Apply proxy to all other paths
	mux.Handle("/", proxyServer)

	// 3. Setup Server
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.ListenAddress, cfg.Server.Port),
		Handler: mux,
		// Advanced timeouts
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// 4. Graceful Shutdown Logic
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		sig := <-sigChan
		fmt.Printf("\nShutting down server via signal %s...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			fmt.Printf("Server shutdown error: %s", err)
		}
	}()

	// 5. Start Server
	fmt.Printf("🚀 Advanced Proxy Server started on port %d", cfg.Server.Port)
	fmt.Printf("🔧 Admin Panel: http://%s:%d/admin", cfg.Server.ListenAddress, cfg.Server.Port)
	fmt.Printf("🔗 Target: %s", cfg.Proxy.TargetURL)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(fmt.Sprintf("Server failed: %s", err))
	}
}

func handleIndex(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Serve a simple admin dashboard HTML (Same as before)
		w.Header().Set("Content-Type", "text/html")
		// You can load this from a file too
		htmlContent := `...Your index HTML string...`
		w.Write([]byte(htmlContent))
	}
}

func handleSetTarget(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		target := r.FormValue("target_url")
		// Update Config (In memory only for this session unless you add file writing)
		// Ideally, update viper config and re-instantiate proxy if target changes
		fmt.Printf("Target updated to: %s", target)

		// Persist to viper (in memory)
		cfg.Proxy.TargetURL = target

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}
