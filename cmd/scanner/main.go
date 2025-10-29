package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"cloud.google.com/go/pubsub"

	"github.com/danielhoward314/mini-scan/config"
	"github.com/danielhoward314/mini-scan/pkg/scanning"
)

var (
	services = []string{"HTTP", "SSH", "DNS"}
)

func main() {
	cfg, err := config.GetConfigScanner()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	if cfg == nil {
		log.Fatal("invalid configuration")
	}

	ctx := context.Background()

	client, err := pubsub.NewClient(ctx, cfg.PubSubProjectId)
	if err != nil {
		panic(err)
	}

	topic := client.Topic(cfg.PubSubTopic)

	for range time.Tick(time.Second) {

		scan := &scanning.Scan{
			Ip:        fmt.Sprintf("1.1.1.%d", rand.Intn(255)),
			Port:      uint32(rand.Intn(65535)),
			Service:   services[rand.Intn(len(services))],
			Timestamp: time.Now().Unix(),
		}

		serviceResp := fmt.Sprintf("service response: %d", rand.Intn(100))

		if rand.Intn(2) == 0 {
			scan.DataVersion = scanning.V1
			scan.Data = &scanning.V1Data{ResponseBytesUtf8: []byte(serviceResp)}
		} else {
			scan.DataVersion = scanning.V2
			scan.Data = &scanning.V2Data{ResponseStr: serviceResp}
		}

		encoded, err := json.Marshal(scan)
		if err != nil {
			panic(err)
		}

		_, err = topic.Publish(ctx, &pubsub.Message{Data: encoded}).Get(ctx)
		if err != nil {
			panic(err)
		}
	}
}
