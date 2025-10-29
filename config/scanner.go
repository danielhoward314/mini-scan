package config

import (
	"strings"

	"github.com/spf13/viper"
)

// ConfigScanner holds the scanner service configuration
type ConfigScanner struct {
	PubSubHost      string
	PubSubProjectId string
	PubSubTopic     string
}

// GetConfigScanner loads scanner service configuration from environment variables or defaults
func GetConfigScanner() (*ConfigScanner, error) {
	configScanner := &ConfigScanner{}

	v := viper.New()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	configScanner.setDefaults(v)

	err := configScanner.bindEnvVars(v)
	if err != nil {
		return nil, err
	}

	configScanner.PubSubHost = strings.TrimSpace(v.GetString("pubsub.emulator_host"))
	configScanner.PubSubProjectId = strings.TrimSpace(v.GetString("pubsub.project_id"))
	configScanner.PubSubTopic = strings.TrimSpace(v.GetString("pubsub.topic"))

	return configScanner, nil
}

func (cs *ConfigScanner) setDefaults(v *viper.Viper) {
	v.SetDefault("pubsub.emulator_host", "pubsub:8085")
	v.SetDefault("pubsub.project_id", "test-project")
	v.SetDefault("pubsub.topic", "scan-topic")
}

func (cs *ConfigScanner) bindEnvVars(v *viper.Viper) error {
	var err error
	err = v.BindEnv("pubsub.emulator_host", "PUBSUB_EMULATOR_HOST")
	if err != nil {
		return err
	}
	err = v.BindEnv("pubsub.project_id", "PUBSUB_PROJECT_ID")
	if err != nil {
		return err
	}
	err = v.BindEnv("pubsub.topic", "PUBSUB_TOPIC")
	if err != nil {
		return err
	}

	return nil
}
