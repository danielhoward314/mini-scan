package config_test

import (
	"os"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/danielhoward314/mini-scan/config"
)

var _ = ginkgo.Describe("GetConfigIngester", func() {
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
		for _, k := range []string{
			"DATABASE_HOST", "DATABASE_NAME", "DATABASE_PASSWORD", "DATABASE_PORT",
			"DATABASE_SSLMODE", "DATABASE_TYPE", "DATABASE_USER",
			"PUBSUB_EMULATOR_HOST", "PUBSUB_PROJECT_ID", "PUBSUB_SUBSCRIPTION",
		} {
			_ = os.Unsetenv(k)
		}
		for k, v := range snapshot {
			_ = os.Setenv(k, v)
		}
	}

	ginkgo.BeforeEach(func() {
		originalEnv = saveEnv(
			"DATABASE_HOST", "DATABASE_NAME", "DATABASE_PASSWORD", "DATABASE_PORT",
			"DATABASE_SSLMODE", "DATABASE_TYPE", "DATABASE_USER",
			"PUBSUB_EMULATOR_HOST", "PUBSUB_PROJECT_ID", "PUBSUB_SUBSCRIPTION",
		)
		restoreEnv(map[string]string{}) // clear before each test
	})

	ginkgo.AfterEach(func() {
		restoreEnv(originalEnv)
	})

	ginkgo.Context("when no environment variables are set", func() {
		ginkgo.It("returns the default configuration", func() {
			cfg, err := config.GetConfigIngester()
			Expect(err).To(BeNil())
			Expect(cfg).ToNot(BeNil())

			Expect(cfg.DriverName).To(Equal("postgres"))
			Expect(cfg.DataSourceName).To(ContainSubstring("host=postgres"))
			Expect(cfg.DataSourceName).To(ContainSubstring("dbname=mini_scan"))
			Expect(cfg.DataSourceName).To(ContainSubstring("user=postgres"))

			Expect(cfg.PubSubHost).To(Equal("pubsub:8085"))
			Expect(cfg.PubSubProjectId).To(Equal("test-project"))
			Expect(cfg.PubSubSubscription).To(Equal("scan-sub"))
		})
	})

	ginkgo.Context("when environment variables are set for database and pubsub", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("DATABASE_HOST", "db.example.com")
			_ = os.Setenv("DATABASE_NAME", "customdb")
			_ = os.Setenv("DATABASE_PASSWORD", "secret")
			_ = os.Setenv("DATABASE_PORT", "6543")
			_ = os.Setenv("DATABASE_SSLMODE", "require")
			_ = os.Setenv("DATABASE_TYPE", "postgres")
			_ = os.Setenv("DATABASE_USER", "customuser")

			_ = os.Setenv("PUBSUB_EMULATOR_HOST", "localhost:9999")
			_ = os.Setenv("PUBSUB_PROJECT_ID", "env-project")
			_ = os.Setenv("PUBSUB_SUBSCRIPTION", "env-sub")
		})

		ginkgo.It("overrides defaults with environment variable values", func() {
			cfg, err := config.GetConfigIngester()
			Expect(err).To(BeNil())
			Expect(cfg).ToNot(BeNil())

			Expect(cfg.DriverName).To(Equal("postgres"))
			Expect(cfg.DataSourceName).To(ContainSubstring("host=db.example.com"))
			Expect(cfg.DataSourceName).To(ContainSubstring("dbname=customdb"))
			Expect(cfg.DataSourceName).To(ContainSubstring("user=customuser"))
			Expect(cfg.DataSourceName).To(ContainSubstring("port=6543"))
			Expect(cfg.DataSourceName).To(ContainSubstring("sslmode=require"))
			Expect(cfg.DataSourceName).To(ContainSubstring("password=secret"))

			Expect(cfg.PubSubHost).To(Equal("localhost:9999"))
			Expect(cfg.PubSubProjectId).To(Equal("env-project"))
			Expect(cfg.PubSubSubscription).To(Equal("env-sub"))
		})
	})

	ginkgo.Context("when database type is unsupported", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("DATABASE_TYPE", "mysql")
		})

		ginkgo.It("returns an error", func() {
			cfg, err := config.GetConfigIngester()
			Expect(cfg).To(BeNil())
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("unsupported database type: mysql"))
		})
	})

	ginkgo.Context("when values contain extra spaces", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("DATABASE_TYPE", "  postgres  ")
			_ = os.Setenv("PUBSUB_PROJECT_ID", "  project-spaces  ")
		})

		ginkgo.It("trims whitespace from configuration values", func() {
			cfg, err := config.GetConfigIngester()
			Expect(err).To(BeNil())
			Expect(cfg.DriverName).To(Equal("postgres"))
			Expect(cfg.PubSubProjectId).To(Equal("project-spaces"))
		})
	})
})
