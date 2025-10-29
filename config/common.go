package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func buildDataSourceName(v *viper.Viper, dbType, dbName string) (string, error) {
	switch dbType {
	case "postgres":
		return buildPostgresURL(v, dbName), nil
	default:
		return "", fmt.Errorf("unsupported database type: %s", dbType)
	}
}

func buildPostgresURL(v *viper.Viper, dbName string) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		strings.TrimSpace(v.GetString("database.host")),
		v.GetInt("database.port"),
		strings.TrimSpace(v.GetString("database.user")),
		strings.TrimSpace(v.GetString("database.password")),
		dbName,
		strings.TrimSpace(v.GetString("database.sslmode")),
	)
}
