package config_test

import (
	"os"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/danielhoward314/mini-scan/config"
)

var _ = ginkgo.Describe("GetConfigScanner", func() {
	var (
		originalEnv map[string]string
	)

	saveEnv := func(keys ...string) map[string]string {
		snapshot := make(map[string]string)
		for _, k := range keys {
			if val, ok := os.LookupEnv(k); ok {
				snapshot[k] = val
			}
		}
		return snapshot
	}

	restoreEnv := func(snapshot map[string]string) {
		for _, k := range []string{"PUBSUB_EMULATOR_HOST", "PUBSUB_PROJECT_ID", "PUBSUB_TOPIC"} {
			_ = os.Unsetenv(k)
		}
		for k, v := range snapshot {
			_ = os.Setenv(k, v)
		}
	}

	ginkgo.BeforeEach(func() {
		originalEnv = saveEnv("PUBSUB_EMULATOR_HOST", "PUBSUB_PROJECT_ID", "PUBSUB_TOPIC")
		for _, k := range []string{"PUBSUB_EMULATOR_HOST", "PUBSUB_PROJECT_ID", "PUBSUB_TOPIC"} {
			_ = os.Unsetenv(k)
		}
	})

	ginkgo.AfterEach(func() {
		restoreEnv(originalEnv)
	})

	ginkgo.Context("when no environment variables are set", func() {
		ginkgo.It("returns the default configuration", func() {
			cfg, err := config.GetConfigScanner()
			Expect(err).To(BeNil())
			Expect(cfg).ToNot(BeNil())

			Expect(cfg.PubSubHost).To(Equal("pubsub:8085"))
			Expect(cfg.PubSubProjectId).To(Equal("test-project"))
			Expect(cfg.PubSubTopic).To(Equal("scan-topic"))
		})
	})

	ginkgo.Context("when environment variables are set", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("PUBSUB_EMULATOR_HOST", "localhost:9999")
			_ = os.Setenv("PUBSUB_PROJECT_ID", "env-project")
			_ = os.Setenv("PUBSUB_TOPIC", "env-topic")
		})

		ginkgo.It("overrides defaults with environment variable values", func() {
			cfg, err := config.GetConfigScanner()
			Expect(err).To(BeNil())
			Expect(cfg).ToNot(BeNil())

			Expect(cfg.PubSubHost).To(Equal("localhost:9999"))
			Expect(cfg.PubSubProjectId).To(Equal("env-project"))
			Expect(cfg.PubSubTopic).To(Equal("env-topic"))
		})
	})

	ginkgo.Context("when environment variables contain leading/trailing spaces", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("PUBSUB_EMULATOR_HOST", "  spaced-host  ")
			_ = os.Setenv("PUBSUB_PROJECT_ID", "  spaced-project  ")
			_ = os.Setenv("PUBSUB_TOPIC", "  spaced-topic  ")
		})

		ginkgo.It("trims spaces from configuration values", func() {
			cfg, err := config.GetConfigScanner()
			Expect(err).To(BeNil())
			Expect(cfg.PubSubHost).To(Equal("spaced-host"))
			Expect(cfg.PubSubProjectId).To(Equal("spaced-project"))
			Expect(cfg.PubSubTopic).To(Equal("spaced-topic"))
		})
	})
})
