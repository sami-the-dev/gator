package config

import (
	"encoding/json"
	"os"

	"github.com/sami-the-dev/gator/internal/database"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}
type State struct {
	Config *Config
	Db     *database.Queries
}

func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return os.WriteFile(homeDir+"/.gatorconfig.json", data, 0644)
}

func Read() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(homeDir + "/.gatorconfig.json")
	if err != nil {
		return Config{}, err
	}
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}
	return config, nil
}
