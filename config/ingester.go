package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// ConfigIngester holds the ingester service configuration
type ConfigIngester struct {
	DataSourceName     string
	DriverName         string
	PubSubHost         string
	PubSubProjectId    string
	PubSubSubscription string
}

// GetConfigIngester loads ingester service configuration from environment variables or defaults
func GetConfigIngester() (*ConfigIngester, error) {
	configIngester := &ConfigIngester{}

	v := viper.New()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	configIngester.setDefaults(v)

	err := configIngester.bindEnvVars(v)
	if err != nil {
		return nil, err
	}

	dbType := strings.TrimSpace(v.GetString("database.type"))
	var driverName string

	switch dbType {
	case "postgres":
		driverName = "postgres"
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}

	dbName := strings.TrimSpace(v.GetString("database.name"))

	dataSourceName, err := buildDataSourceName(v, dbType, dbName)
	if err != nil {
		return nil, fmt.Errorf("failed to build application database connection: %w", err)
	}

	configIngester.DataSourceName = dataSourceName
	configIngester.DriverName = driverName
	configIngester.PubSubHost = strings.TrimSpace(v.GetString("pubsub.emulator_host"))
	configIngester.PubSubProjectId = strings.TrimSpace(v.GetString("pubsub.project_id"))
	configIngester.PubSubSubscription = strings.TrimSpace(v.GetString("pubsub.subscription"))

	return configIngester, nil
}

func (ci *ConfigIngester) setDefaults(v *viper.Viper) {
	v.SetDefault("database.host", "postgres")
	v.SetDefault("database.name", "mini_scan")
	v.SetDefault("database.password", "postgres")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.type", "postgres")
	v.SetDefault("database.user", "postgres")

	v.SetDefault("pubsub.emulator_host", "pubsub:8085")
	v.SetDefault("pubsub.project_id", "test-project")
	v.SetDefault("pubsub.subscription", "scan-sub")
}

func (ci *ConfigIngester) bindEnvVars(v *viper.Viper) error {
	var err error
	err = v.BindEnv("database.host", "DATABASE_HOST")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.application_name", "DATABASE_NAME")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.password", "DATABASE_PASSWORD")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.port", "DATABASE_PORT")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.sslmode", "DATABASE_SSLMODE")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.type", "DATABASE_TYPE")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.user", "DATABASE_USER")
	if err != nil {
		return err
	}

	err = v.BindEnv("pubsub.emulator_host", "PUBSUB_EMULATOR_HOST")
	if err != nil {
		return err
	}
	err = v.BindEnv("pubsub.project_id", "PUBSUB_PROJECT_ID")
	if err != nil {
		return err
	}
	err = v.BindEnv("pubsub.subscription", "PUBSUB_SUBSCRIPTION")
	if err != nil {
		return err
	}

	return nil
}
