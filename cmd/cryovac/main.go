package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lacsar712/cryovac/internal/api"
	"github.com/lacsar712/cryovac/internal/app"
	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/config"
	"github.com/lacsar712/cryovac/internal/web"
)

func main() {
	cfgPath := flag.String("config", "", "path to JSON config file")
	flag.Parse()
	cfg, err := config.Load(*cfgPath)
	if err != nil { log.Fatalf("config: %v", err) }
	application := app.New(cfg, clock.NewReal())
	apiServer := api.NewServer(application)
	handler, err := web.Handler(apiServer)
	if err != nil { log.Fatalf("web: %v", err) }
	srv := &http.Server{Addr: cfg.ListenAddr, Handler: handler, ReadTimeout: 15 * time.Second, WriteTimeout: 60 * time.Second}
	go func() {
		log.Printf("cryovac listening on %s", cfg.ListenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { log.Fatalf("server: %v", err) }
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
