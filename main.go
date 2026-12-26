// Package main is the entrypoint that embeds the built frontend and starts the Go Fiber server.
package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"syscall"

	"lifetime/server/config"
	"lifetime/server/core/monitor"
	"lifetime/server/router"
)

//go:embed all:web/dist
var embeddedFrontend embed.FS

// Version is injected at build time via -ldflags="-X main.Version=...".
var Version = "0.1.0"

func main() {
	cfg := config.Load()

	db, err := config.NewDatabase(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	webFS, err := fs.Sub(embeddedFrontend, "web/dist")
	if err != nil {
		log.Fatalf("failed to load embedded frontend: %v", err)
	}

	workerCtx, cancelWorkers := context.WithCancel(context.Background())
	engine := monitor.NewEngine(db)
	engine.Start(workerCtx)

	app := router.NewApp(db, webFS, cfg.JWTSecret, Version, cfg.HotReload)

	fmt.Printf("Lifetime v%s (SWCS Foundation)\n", Version)
	log.Printf("SQLite (Pure Go): %s", cfg.DBPath)
	log.Printf("Router: %d endpoints registered", len(app.GetRoutes(true)))
	log.Printf("Listening on http://127.0.0.1:%s", cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		cancelWorkers()
		_ = app.Shutdown()
	}()

	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server exited: %v", err)
	}
	cancelWorkers()
	engine.Wait()
	db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	if sqlDB, dbErr := db.DB(); dbErr == nil {
		_ = sqlDB.Close()
	}
}
