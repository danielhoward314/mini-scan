package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"cloud.google.com/go/pubsub"
	_ "github.com/lib/pq"

	"github.com/danielhoward314/mini-scan/config"
	"github.com/danielhoward314/mini-scan/pkg/dao"
	"github.com/danielhoward314/mini-scan/pkg/dao/postgres"
	"github.com/danielhoward314/mini-scan/pkg/scanning"
)

const (
	WorkerCount = 10
	QueueSize   = 100
)

func main() {
	cfg, err := config.GetConfigIngester()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	if cfg == nil {
		log.Fatal("invalid configuration")
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	logger.Info(fmt.Sprintf("connecting to %s", cfg.DriverName))
	db, err := sql.Open(cfg.DriverName, cfg.DataSourceName)
	if err != nil {
		log.Fatal("Error connecting to postgres:", err)
	}
	defer db.Close()

	var datastore *dao.Datastore
	switch cfg.DriverName {
	case "postgres":
		datastore = postgres.NewDatastore(db)
	default:
		log.Fatal("invalid database driver")
	}
	if datastore == nil {
		log.Fatal("invalid datastore implementation")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	// background goroutine to receive OS signals to shut down
	go func() {
		<-sigCh
		logger.Info("shutdown signal received")
		// context cancellation propagates to `Receive`
		// causing it to stop blocking
		cancel()
	}()

	client, err := pubsub.NewClient(ctx, cfg.PubSubProjectId)
	if err != nil {
		log.Fatal("Error connecting to Pub/Sub:", err)
	}
	defer client.Close()

	subscription := client.Subscription(cfg.PubSubSubscription)
	subscription.ReceiveSettings.NumGoroutines = 1
	subscription.ReceiveSettings.MaxOutstandingMessages = QueueSize

	// create a worker pool of goroutines to process messages
	// use wait group to allow workers to drain messages on shutdown
	jobs := make(chan *pubsub.Message, QueueSize)
	var wg sync.WaitGroup
	for i := 0; i < WorkerCount; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, datastore, logger, &wg)
	}

	// `Receive` blocks until context is canceled or a non-retryable error occurs
	err = subscription.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		select {
		case jobs <- msg:
		case <-ctx.Done():
			msg.Nack()
		}
	})

	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("subscription.Receive failed", "error", err)
	}

	// tell workers to drain by closing the jobs channel
	close(jobs)
	// wait for them to finish draining
	wg.Wait()
	logger.Info("all workers exited, shutting down")
}

func worker(ctx context.Context, id int, jobs <-chan *pubsub.Message, datastore *dao.Datastore, logger *slog.Logger, wg *sync.WaitGroup) {
	// make sure wait group decrements when we exit the infinite loop
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			logger.Info("worker shutting down", "id", id)
			return
		case msg, ok := <-jobs:
			if !ok {
				logger.Info("job channel closed", "id", id)
				return
			}

			var scan scanning.Scan
			if err := json.Unmarshal(msg.Data, &scan); err != nil {
				logger.Error("failed to unmarshal scan", "error", err)
				msg.Nack()
				continue
			}

			responseStr, err := scan.NormalizeResponse()
			if err != nil {
				logger.Error("normalize failed", "error", err)
				msg.Nack()
				continue
			}

			daoScan := &dao.Scan{
				Ip:        scan.Ip,
				Port:      scan.Port,
				Service:   scan.Service,
				Timestamp: time.Unix(scan.Timestamp, 0).UTC(),
				Response:  responseStr,
			}

			if err := datastore.Scans.Upsert(ctx, daoScan); err != nil {
				logger.Error("upsert failed", "error", err)
				msg.Nack()
				continue
			}

			msg.Ack()
		}
	}
}
