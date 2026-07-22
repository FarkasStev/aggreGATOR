package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func Read() *Config {
	configFile, err := os.ReadFile(getHomePath())
	if err != nil {
		panic(err)
	}

	var config Config

	if err := json.Unmarshal(configFile, &config); err != nil {
		panic(err)
	}

	return &config

}

func getHomePath() string {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		panic(err)
	}
	path := filepath.Join(homeDir, configFileName)
	return path
}

func (c *Config) SetUser(user string) {
	c.CurrentUserName = user

	data, err := json.Marshal(c)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(getHomePath(), data, 0777)

	if err != nil {
		panic(err)
	}

}
