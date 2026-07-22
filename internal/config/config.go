package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	DbURL           string
	CurrentUserName string
}

func Read() *Config {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		panic(err)
	}
	path := filepath.Join(homeDir, ".gatorconfig.json")

	configFile, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(configFile))

	return nil

}
