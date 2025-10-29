package config_test

import (
	"os"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/danielhoward314/mini-scan/config"
)

var _ = ginkgo.Describe("GetConfigCLI", func() {
	var originalEnv map[string]string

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
			"DATABASE_APPLICATION_NAME", "DATABASE_HOST", "DATABASE_MAIN_NAME",
			"DATABASE_PASSWORD", "DATABASE_PORT", "DATABASE_SSLMODE",
			"DATABASE_TYPE", "DATABASE_USER",
		} {
			_ = os.Unsetenv(k)
		}
		for k, v := range snapshot {
			_ = os.Setenv(k, v)
		}
	}

	ginkgo.BeforeEach(func() {
		originalEnv = saveEnv(
			"DATABASE_APPLICATION_NAME", "DATABASE_HOST", "DATABASE_MAIN_NAME",
			"DATABASE_PASSWORD", "DATABASE_PORT", "DATABASE_SSLMODE",
			"DATABASE_TYPE", "DATABASE_USER",
		)
		restoreEnv(map[string]string{}) // clear
	})

	ginkgo.AfterEach(func() {
		restoreEnv(originalEnv)
	})

	ginkgo.Context("when no environment variables are set", func() {
		ginkgo.It("returns default configuration values", func() {
			cfg, err := config.GetConfigCLI()
			Expect(err).To(BeNil())
			Expect(cfg).ToNot(BeNil())

			Expect(cfg.DriverName).To(Equal("postgres"))
			Expect(cfg.AppDBName).To(Equal("mini_scan"))
			Expect(cfg.MainDBName).To(Equal("postgres"))

			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("dbname=mini_scan"))
			Expect(cfg.MainDBDataSourceName).To(ContainSubstring("dbname=postgres"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("host=postgres"))
			Expect(cfg.MainDBDataSourceName).To(ContainSubstring("host=postgres"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("user=postgres"))
		})
	})

	ginkgo.Context("when environment variables override defaults", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("DATABASE_APPLICATION_NAME", "cli_appdb")
			_ = os.Setenv("DATABASE_MAIN_NAME", "cli_maindb")
			_ = os.Setenv("DATABASE_HOST", "db.internal")
			_ = os.Setenv("DATABASE_PASSWORD", "secretpw")
			_ = os.Setenv("DATABASE_PORT", "6432")
			_ = os.Setenv("DATABASE_SSLMODE", "require")
			_ = os.Setenv("DATABASE_TYPE", "postgres")
			_ = os.Setenv("DATABASE_USER", "cli_user")
		})

		ginkgo.It("populates config from environment variables", func() {
			cfg, err := config.GetConfigCLI()
			Expect(err).To(BeNil())
			Expect(cfg).ToNot(BeNil())

			Expect(cfg.DriverName).To(Equal("postgres"))
			Expect(cfg.AppDBName).To(Equal("cli_appdb"))
			Expect(cfg.MainDBName).To(Equal("cli_maindb"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("dbname=cli_appdb"))
			Expect(cfg.MainDBDataSourceName).To(ContainSubstring("dbname=cli_maindb"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("host=db.internal"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("user=cli_user"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("port=6432"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("sslmode=require"))
			Expect(cfg.AppDBDataSourceName).To(ContainSubstring("password=secretpw"))
		})
	})

	ginkgo.Context("when database type is unsupported", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("DATABASE_TYPE", "mysql")
		})

		ginkgo.It("returns an error", func() {
			cfg, err := config.GetConfigCLI()
			Expect(cfg).To(BeNil())
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("unsupported database type: mysql"))
		})
	})

	ginkgo.Context("when environment variables contain whitespace", func() {
		ginkgo.BeforeEach(func() {
			_ = os.Setenv("DATABASE_APPLICATION_NAME", "  spaced_app  ")
			_ = os.Setenv("DATABASE_MAIN_NAME", "  spaced_main  ")
			_ = os.Setenv("DATABASE_TYPE", "  postgres  ")
		})

		ginkgo.It("trims spaces around values", func() {
			cfg, err := config.GetConfigCLI()
			Expect(err).To(BeNil())
			Expect(cfg.DriverName).To(Equal("postgres"))
			Expect(cfg.AppDBName).To(Equal("spaced_app"))
			Expect(cfg.MainDBName).To(Equal("spaced_main"))
		})
	})
})
