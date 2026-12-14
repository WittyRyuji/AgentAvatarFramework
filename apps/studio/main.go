package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func defaultAAFBaseDir() string {
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		return filepath.Join(base, "AAF")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".aaf")
}

func main() {
	base := defaultAAFBaseDir()
	addr := flag.String("addr", "127.0.0.1:47930", "Loopback address for AAF Studio (falls back to :0 if occupied)")
	wsDir := flag.String("workspace", filepath.Join(base, "studio"), "AAF Studio workspace directory")
	packsDir := flag.String("packs-dir", filepath.Join(base, "packs"), "Installed .aafpack directory")
	cacheDir := flag.String("cache-dir", filepath.Join(base, "cache"), "Unpacked runtime pack cache directory")
	discPath := flag.String("discovery", "", "Optional runtime.json path override")
	noOpen := flag.Bool("no-open", false, "Do not auto-open desktop app window")
	flag.Parse()

	ws := &Workspace{
		RootDir:  *wsDir,
		PacksDir: *packsDir,
		CacheDir: *cacheDir,
	}
	srv := NewStudioServer(ws, *discPath)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("listen AAF Studio: %v", err)
		}
	}
	url := "http://" + ln.Addr().String()
	httpSrv := &http.Server{Handler: srv.Handler()}

	fmt.Printf("AAF Studio running at %s (workspace: %s)\n", url, *wsDir)
	if !*noOpen {
		go func() {
			time.Sleep(180 * time.Millisecond)
			openStudioWindow(url)
		}()
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()

	if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatalf("AAF Studio server error: %v", err)
	}
}
