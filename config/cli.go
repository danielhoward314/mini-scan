package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// ConfigCLI holds the cli configuration
type ConfigCLI struct {
	AppDBName            string
	AppDBDataSourceName  string
	DriverName           string
	MainDBName           string
	MainDBDataSourceName string
}

// GetConfigCLI loads cli configuration from environment variables or defaults
func GetConfigCLI() (*ConfigCLI, error) {
	configCLI := &ConfigCLI{}

	v := viper.New()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	configCLI.setDefaults(v)

	err := configCLI.bindEnvVars(v)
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

	appDBName := strings.TrimSpace(v.GetString("database.application_name"))

	appDBDataSourceName, err := buildDataSourceName(v, dbType, appDBName)
	if err != nil {
		return nil, fmt.Errorf("failed to build application database connection: %w", err)
	}

	mainDBName := strings.TrimSpace(v.GetString("database.main_name"))

	mainDBDataSourceName, err := buildDataSourceName(v, dbType, mainDBName)
	if err != nil {
		return nil, fmt.Errorf("failed to build application database connection: %w", err)
	}

	configCLI.AppDBName = appDBName
	configCLI.AppDBDataSourceName = appDBDataSourceName
	configCLI.DriverName = driverName
	configCLI.MainDBName = mainDBName
	configCLI.MainDBDataSourceName = mainDBDataSourceName

	return configCLI, nil
}

func (cc *ConfigCLI) setDefaults(v *viper.Viper) {
	v.SetDefault("database.host", "postgres")
	v.SetDefault("database.main_name", "postgres")
	v.SetDefault("database.application_name", "mini_scan")
	v.SetDefault("database.password", "postgres")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.type", "postgres")
	v.SetDefault("database.user", "postgres")
}

func (cc *ConfigCLI) bindEnvVars(v *viper.Viper) error {
	var err error
	err = v.BindEnv("database.application_name", "DATABASE_APPLICATION_NAME")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.host", "DATABASE_HOST")
	if err != nil {
		return err
	}
	err = v.BindEnv("database.main_name", "DATABASE_MAIN_NAME")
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
	return nil
}
