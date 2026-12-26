// Package main is the entrypoint that embeds the built frontend and starts the Go Fiber server.
package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"

	"lifetime/server/config"
	"lifetime/server/core/archive"
	"lifetime/server/core/monitor"
	"lifetime/server/core/updater"
	authService "lifetime/server/modules/auth/service"
	"lifetime/server/router"
	"lifetime/server/version"
)

//go:embed all:web/dist
var embeddedFrontend embed.FS

// Version defaults to version.AppVersion ("v0" locally, replaced in CI release builds) and can also be overridden via -ldflags.
var Version = version.AppVersion

func main() {
	if len(os.Args) >= 2 && (os.Args[1] == "version" || os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println(Version)
		return
	}

	cfg := config.Load()

	db, err := config.NewDatabase(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	if len(os.Args) >= 3 && os.Args[1] == "reset" && os.Args[2] == "totp" {
		svc := authService.New(db, cfg.JWTSecret)
		if err := svc.DisableTOTP(context.Background()); err != nil {
			log.Fatalf("failed to reset TOTP: %v", err)
		}
		db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		fmt.Println("TOTP two-factor authentication has been disabled.")
		return
	}

	storageDir := filepath.Dir(cfg.DBPath)
	records := archive.NewRecordStore(storageDir)
	if _, err := records.ForTime(time.Now().UTC()); err != nil {
		log.Fatalf("failed to initialize yearly record database: %v", err)
	}

	webFS, err := fs.Sub(embeddedFrontend, "web/dist")
	if err != nil {
		log.Fatalf("failed to load embedded frontend: %v", err)
	}

	workerCtx, cancelWorkers := context.WithCancel(context.Background())
	engine := monitor.NewEngine(db, records)
	engine.Start(workerCtx)

	upd := updater.New(Version)
	upd.Start(workerCtx)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	var wantsRestart atomic.Bool
	onRestart := func() {
		wantsRestart.Store(true)
		select {
		case quit <- syscall.SIGTERM:
		default:
		}
	}

	app := router.NewApp(db, records, webFS, cfg.JWTSecret, Version, cfg.HotReload, upd, onRestart)

	fmt.Printf("Lifetime %s (SWCS Foundation)\n", Version)
	log.Printf("Main SQLite (Pure Go): %s", cfg.DBPath)
	log.Printf("Yearly Records Dir: %s/<year>.db", storageDir)
	log.Printf("Router: %d endpoints registered", len(app.GetRoutes(true)))
	log.Printf("Listening on http://127.0.0.1:%s", cfg.Port)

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
	records.CloseAll()
	db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	if sqlDB, dbErr := db.DB(); dbErr == nil {
		_ = sqlDB.Close()
	}

	if wantsRestart.Load() {
		if !isSupervisedProcess() {
			if execPath, execErr := os.Executable(); execErr == nil {
				cmd := exec.Command(execPath, os.Args[1:]...) // #nosec G204 -- self-restart using own executable path
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				cmd.Stdin = os.Stdin
				if startErr := cmd.Start(); startErr != nil {
					log.Printf("updater: failed to spawn restarted process: %v", startErr)
				}
			}
		}
	}
}

func isSupervisedProcess() bool {
	if os.Getenv("INVOCATION_ID") != "" || os.Getenv("XPC_SERVICE_NAME") != "" {
		return true
	}
	_, err := os.Stat("/.dockerenv")
	return err == nil
}
