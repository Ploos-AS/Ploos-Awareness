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
	"syscall"
	"time"

	"github.com/Ploos-AS/Ploos-Awareness/internal/engine"
	"github.com/Ploos-AS/Ploos-Awareness/internal/engine/api"
	"github.com/Ploos-AS/Ploos-Awareness/internal/engine/storage"
)

func main() {
	if err := run(); err != nil {
		log.Printf("awareness-engine: %v", err)
		os.Exit(1)
	}
}
func run() error {
	fs := flag.NewFlagSet("awareness-engine", flag.ContinueOnError)
	configPath := fs.String("config", "/etc/awareness/engine.yaml", "engine YAML configuration")
	root := fs.String("root", "/app", "read-only application root containing profiles and packs")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	cfgFile, err := os.Open(*configPath)
	if err != nil {
		return err
	}
	runtime, err := engine.ReadConfig(cfgFile, *root)
	closeErr := cfgFile.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	store, err := storage.Open(runtime.Config.Storage.Path)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.PutSources(context.Background(), runtime.Sources); err != nil {
		return err
	}
	if _, err := store.Purge(context.Background(), runtime.Config.Storage.RetentionDays, time.Now().UTC()); err != nil {
		return err
	}
	if _, err := store.PurgeHealth(context.Background(), runtime.Config.Storage.SourceHealthDays, time.Now().UTC()); err != nil {
		return err
	}
	apiServer := api.New(store, runtime.Config.Instance.ID, runtime.Config.Instance.Name, runtime.Config.Language, runtime.Config.Timezone, runtime.Config.HTTP.MaxPageSize, runtime.Config.HTTP.MaxRequestBytes)
	srv := &http.Server{Handler: apiServer.Handler(), ReadHeaderTimeout: time.Duration(runtime.Config.HTTP.ReadHeaderTimeoutSeconds) * time.Second, IdleTimeout: time.Duration(runtime.Config.HTTP.IdleTimeoutSeconds) * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10, BaseContext: func(net.Listener) context.Context { return context.Background() }}
	listener, err := net.Listen("tcp", runtime.Config.HTTP.Listen)
	if err != nil {
		return err
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(listener) }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			_ = srv.Close()
			return err
		}
		err := <-errCh
		if err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	}
}
