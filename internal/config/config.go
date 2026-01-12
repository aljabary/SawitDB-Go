package config

import (
	"bufio"
	"os"
	"strings"

	"github.com/WowoEngine/SawitDB-Go/internal/constant"
)

type Config struct {
	cdcAdapter  string
	cdcFilePath string
	logPath     string
}

func NewConfig() *Config {
	return &Config{
		cdcAdapter:  os.Getenv(constant.CDC_ADAPTER),
		cdcFilePath: os.Getenv(constant.CDC_PATH),
		logPath:     os.Getenv(constant.LOG_PATH),
	}
}

func (c *Config) CdcAdapter() string {
	return c.cdcAdapter
}
func (c *Config) CdcFilePath() string {
	return c.cdcFilePath
}
func (c *Config) LogPath() string {
	return c.logPath
}

// LoadEnv membaca file .env dan memasukkan ke environment variable
func LoadEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// skip comment & empty line
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		value = strings.Trim(value, `"'`)

		os.Setenv(key, value)
	}

	return scanner.Err()
}
