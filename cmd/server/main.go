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

	"roastcraft-batch-lab-yq/internal/bootstrap"
	"roastcraft-batch-lab-yq/internal/config"
)

func main() {
	configPath := flag.String("config", "config/config.json", "configuration path")
	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	app := bootstrap.Build(cfg)
	static := http.FileServer(http.Dir("web/dist"))
	server := &http.Server{Addr: cfg.ListenAddr, Handler: app.Handlers.Router(static), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app.Worker.Run(ctx)
	bootstrapState := app.Worker.RunOnce()
	log.Printf("worker bootstrap: journal=%v pending=%d", bootstrapState["journal"], len(app.Worker.PendingWork()))
	go func() {
		log.Printf("roastcraft listening on %s", cfg.ListenAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server stopped: %v", err)
		}
	}()
	<-ctx.Done()
	app.Worker.Stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
}
