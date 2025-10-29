package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"cloud.google.com/go/pubsub"
	_ "github.com/lib/pq"

	"github.com/danielhoward314/mini-scan/config"
	"github.com/danielhoward314/mini-scan/pkg/dao"
	"github.com/danielhoward314/mini-scan/pkg/dao/postgres"
	"github.com/danielhoward314/mini-scan/pkg/scanning"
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

	ctx := context.Background()

	client, err := pubsub.NewClient(ctx, cfg.PubSubProjectId)
	if err != nil {
		log.Fatal("Error connecting to the postgres:", err)
	}

	subscription := client.Subscription(cfg.PubSubSubscription)

	for range time.Tick(time.Second) {
		err := subscription.Receive(ctx, func(ctx context.Context, message *pubsub.Message) {
			fmt.Println(message.Attributes)
			fmt.Println(message.Data)
			fmt.Println(message.ID)
			fmt.Println(message.OrderingKey)
			fmt.Println(message.PublishTime)
			var scan scanning.Scan
			err := json.Unmarshal(message.Data, &scan)
			if err != nil {
				log.Fatal(err.Error())
			}
			fmt.Println(scan)
			err = datastore.Scans.Upsert(ctx, &dao.Scan{
				Ip:          scan.Ip,
				Port:        scan.Port,
				Service:     scan.Service,
				Timestamp:   scan.Timestamp,
				DataVersion: scan.DataVersion,
			})
			if err != nil {
				log.Fatal(err.Error())
			}
		})
		if err != nil {
			log.Fatal(err.Error())
		}
	}
}
